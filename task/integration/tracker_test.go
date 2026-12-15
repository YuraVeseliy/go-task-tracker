package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	academicpb "github.com/student/go-task-tracker/task/internal/pb/academic_api"
	statspb "github.com/student/go-task-tracker/task/internal/pb/stats_api"
	taskpb "github.com/student/go-task-tracker/task/internal/pb/task_api"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type tracker struct {
	tasks, academic, stats endpoint
}

type endpoint struct {
	baseURL string
	client  *http.Client
}

func connect(t *testing.T) tracker {
	t.Helper()
	taskURL := os.Getenv("TRACKER_TEST_TASK_URL")
	academicURL := os.Getenv("TRACKER_TEST_ACADEMIC_URL")
	statsURL := os.Getenv("TRACKER_TEST_STATS_URL")
	if taskURL == "" && academicURL == "" && statsURL == "" {
		t.Skip("set the three TRACKER_TEST URLs or run scripts/test-coverage.ps1")
	}
	if taskURL == "" || academicURL == "" || statsURL == "" {
		t.Fatal("TRACKER_TEST_TASK_URL, TRACKER_TEST_ACADEMIC_URL and TRACKER_TEST_STATS_URL are all required")
	}
	client := &http.Client{Timeout: 3 * time.Second}
	app := tracker{
		tasks:    endpoint{strings.TrimRight(taskURL, "/"), client},
		academic: endpoint{strings.TrimRight(academicURL, "/"), client},
		stats:    endpoint{strings.TrimRight(statsURL, "/"), client},
	}
	for _, probe := range []struct {
		api  endpoint
		path string
		code int
	}{
		{app.tasks, "/users", http.StatusOK},
		{app.academic, "/courses", http.StatusOK},
		{app.stats, "/users/invalid/stats", http.StatusBadRequest},
	} {
		var status int
		var err error
		eventually(t, func() bool {
			status, _, err = probe.api.request(t.Context(), http.MethodGet, probe.path, nil)
			return err == nil && status == probe.code
		}, func() { t.Fatalf("service probe %s%s: HTTP %d, error %v", probe.api.baseURL, probe.path, status, err) })
	}
	return app
}

func TestTasks(t *testing.T) {
	app := connect(t)
	user := app.tasks.createUser(t, " Student ", "")
	if user.Name != "Student" || user.Role != "student" {
		t.Fatalf("wrong name or default role: %v", user)
	}
	var users taskpb.ListUsersResponse
	app.tasks.check(t, http.MethodGet, "/users", nil, http.StatusOK, &users)
	if !slices.ContainsFunc(users.Users, func(listed *taskpb.User) bool { return proto.Equal(listed, user) }) {
		t.Fatal("created student is missing from /users")
	}
	var storedUser taskpb.User
	app.tasks.check(t, http.MethodGet, "/users/"+user.Id, nil, http.StatusOK, &storedUser)
	if !proto.Equal(user, &storedUser) {
		t.Fatalf("stored profile: got %v, want %v", &storedUser, user)
	}

	first := app.tasks.createTask(t, user.Id, "Read Go")
	second := app.tasks.createTask(t, user.Id, "Prepare slides")
	if first.Id == second.Id || first.UserId != user.Id || first.Title != "Read Go" || first.Status != "todo" || first.Version != 1 {
		t.Fatalf("unexpected new tasks: %v and %v", first, second)
	}

	statsPath := "/users/" + user.Id + "/stats"
	var counts statspb.UserStats
	eventually(t, func() bool {
		app.stats.check(t, http.MethodGet, statsPath, nil, http.StatusOK, &counts)
		return counts.Total == 2 && counts.Done == 0 && counts.Percent == 0
	}, func() { t.Fatalf("initial progress: %v", &counts) })
	app.stats.check(t, http.MethodGet, statsPath, nil, http.StatusOK, &counts)
	if !proto.Equal(counts.User, user) || counts.Total != 2 || counts.Done != 0 {
		t.Fatalf("repeated read of initial progress: %v", &counts)
	}

	taskPath := "/tasks/" + first.Id
	var changed, repeated, stored taskpb.Task
	app.tasks.check(t, http.MethodPatch, taskPath+"/status", jsonBody{"status": "done"}, http.StatusOK, &changed)
	app.tasks.check(t, http.MethodPatch, taskPath+"/status", jsonBody{"status": "done"}, http.StatusOK, &repeated)
	app.tasks.check(t, http.MethodGet, taskPath, nil, http.StatusOK, &stored)
	if changed.Status != "done" || changed.Version != first.Version+1 ||
		!proto.Equal(&changed, &repeated) || !proto.Equal(&changed, &stored) {
		t.Fatalf("updated, repeated and stored task: %v, %v, %v", &changed, &repeated, &stored)
	}

	var filtered taskpb.ListTasksResponse
	app.tasks.check(t, http.MethodGet, "/tasks?user_id="+user.Id+"&status=done", nil, http.StatusOK, &filtered)
	if len(filtered.Tasks) != 1 || !proto.Equal(filtered.Tasks[0], &changed) {
		t.Fatalf("wrong list of completed tasks: %v", &filtered)
	}
	eventually(t, func() bool {
		app.stats.check(t, http.MethodGet, statsPath, nil, http.StatusOK, &counts)
		return counts.Total == 2 && counts.Done == 1 && counts.Percent == 50
	}, func() { t.Fatalf("progress after completing a task: %v", &counts) })

	t.Run("invalid_input", func(t *testing.T) {
		app.tasks.check(t, http.MethodPost, "/users", jsonBody{"name": "  "}, http.StatusBadRequest, nil)
		app.tasks.check(t, http.MethodPost, "/users", jsonBody{"name": "Nobody", "role": "invalid"}, http.StatusBadRequest, nil)
		app.tasks.check(t, http.MethodPost, "/tasks", jsonBody{"user_id": uuid.NewString(), "title": "Missing owner"}, http.StatusNotFound, nil)
		app.tasks.check(t, http.MethodGet, "/tasks/"+uuid.NewString(), nil, http.StatusNotFound, nil)
		app.tasks.check(t, http.MethodGet, "/tasks?user_id=invalid", nil, http.StatusBadRequest, nil)
		app.tasks.check(t, http.MethodPatch, taskPath+"/status", jsonBody{"status": "invalid"}, http.StatusBadRequest, nil)
	})
}

func TestAcademic(t *testing.T) {
	app := connect(t)
	teacher := app.tasks.createUser(t, "Teacher", "teacher")
	anotherTeacher := app.tasks.createUser(t, "Another teacher", "teacher")
	alex := app.tasks.createUser(t, "Alex", "student")
	sam := app.tasks.createUser(t, "Sam", "student")
	owner := jsonBody{"teacher_id": teacher.Id}

	app.academic.check(t, http.MethodPost, "/courses", jsonBody{"teacher_id": alex.Id, "title": "Forbidden"}, http.StatusForbidden, nil)
	var course, storedCourse academicpb.Course
	app.academic.check(t, http.MethodPost, "/courses", jsonBody{"teacher_id": teacher.Id, "title": "Go"}, http.StatusCreated, &course)
	coursePath := "/courses/" + course.Id
	app.academic.check(t, http.MethodGet, coursePath, nil, http.StatusOK, &storedCourse)
	if course.Title != "Go" || course.TeacherId != teacher.Id || !proto.Equal(&course, &storedCourse) {
		t.Fatalf("created and stored course: %v, %v", &course, &storedCourse)
	}

	app.academic.check(t, http.MethodPut, coursePath+"/students/"+alex.Id, owner, http.StatusOK, nil)
	first := app.academic.createLab(t, coursePath, teacher.Id, "Channels")
	var enrollment academicpb.Enrollment
	for range 2 {
		app.academic.check(t, http.MethodPut, coursePath+"/students/"+sam.Id, owner, http.StatusOK, &enrollment)
		if enrollment.CourseId != course.Id || enrollment.StudentId != sam.Id {
			t.Fatalf("wrong enrollment: %v", &enrollment)
		}
	}
	second := app.academic.createLab(t, coursePath, teacher.Id, "gRPC")
	var courses academicpb.ListCoursesResponse
	app.academic.check(t, http.MethodGet, "/courses?student_id="+sam.Id, nil, http.StatusOK, &courses)
	if len(courses.Courses) != 1 || !proto.Equal(courses.Courses[0], &course) {
		t.Fatalf("wrong courses for student: %v", &courses)
	}
	var labs academicpb.ListLabsResponse
	app.academic.check(t, http.MethodGet, coursePath+"/labs", nil, http.StatusOK, &labs)
	if len(labs.Labs) != 2 || !slices.ContainsFunc(labs.Labs, func(lab *academicpb.Lab) bool { return proto.Equal(lab, first) }) ||
		!slices.ContainsFunc(labs.Labs, func(lab *academicpb.Lab) bool { return proto.Equal(lab, second) }) {
		t.Fatalf("wrong labs for course: %v", &labs)
	}
	firstLabPath := "/labs/" + first.Id
	secondLabPath := "/labs/" + second.Id
	var storedLab academicpb.Lab
	app.academic.check(t, http.MethodGet, firstLabPath, nil, http.StatusOK, &storedLab)
	if first.CourseId != course.Id || first.Title != "Channels" || !proto.Equal(first, &storedLab) {
		t.Fatalf("created and stored lab: %v, %v", first, &storedLab)
	}

	firstWork := firstLabPath + "/students/" + alex.Id
	secondWork := firstLabPath + "/students/" + sam.Id
	thirdWork := secondLabPath + "/students/" + alex.Id
	gradeFive := jsonBody{"teacher_id": teacher.Id, "grade": 5}
	gradeFour := jsonBody{"teacher_id": teacher.Id, "grade": 4}
	app.academic.check(t, http.MethodPut, firstWork+"/grade", jsonBody{"teacher_id": teacher.Id, "grade": 6}, http.StatusBadRequest, nil)
	app.academic.check(t, http.MethodPut, firstWork+"/grade", gradeFive, http.StatusBadRequest, nil)
	app.academic.check(t, http.MethodPut, firstLabPath+"/students/"+teacher.Id+"/submission", jsonBody{}, http.StatusNotFound, nil)
	for _, workPath := range []string{firstWork, secondWork, thirdWork} {
		var submitted academicpb.LabWork
		app.academic.check(t, http.MethodPut, workPath+"/submission", jsonBody{}, http.StatusOK, &submitted)
		if submitted.Status != "submitted" || submitted.Grade != nil {
			t.Fatalf("invalid submitted work %s: %v", workPath, &submitted)
		}
	}
	app.academic.check(t, http.MethodPut, firstWork+"/grade", jsonBody{"teacher_id": anotherTeacher.Id, "grade": 5}, http.StatusForbidden, nil)
	var graded, repeated, resubmitted academicpb.LabWork
	app.academic.check(t, http.MethodPut, firstWork+"/grade", gradeFive, http.StatusOK, &graded)
	app.academic.check(t, http.MethodPut, secondWork+"/grade", gradeFour, http.StatusOK, nil)
	app.academic.check(t, http.MethodPut, firstWork+"/grade", gradeFive, http.StatusOK, &repeated)
	app.academic.check(t, http.MethodPut, firstWork+"/submission", jsonBody{}, http.StatusOK, &resubmitted)
	if graded.Status != "graded" || graded.GetGrade() != 5 || !proto.Equal(&graded, &repeated) || !proto.Equal(&graded, &resubmitted) {
		t.Fatalf("graded, repeatedly graded and resubmitted work: %v, %v, %v", &graded, &repeated, &resubmitted)
	}

	t.Run("reports", func(t *testing.T) {
		for _, expected := range []struct {
			path                     string
			total, submitted, graded int64
			average                  float64
			missingStudent           string
		}{
			{coursePath + "/stats", 4, 3, 2, 4.5, sam.Id},
			{"/students/" + alex.Id + "/stats", 2, 2, 1, 5, ""},
			{firstLabPath + "/stats", 2, 2, 2, 4.5, ""},
			{secondLabPath + "/stats", 2, 1, 0, 0, sam.Id},
		} {
			var report statspb.LabStats
			eventually(t, func() bool {
				app.stats.check(t, http.MethodGet, expected.path, nil, http.StatusOK, &report)
				return report.Total == expected.total && report.Submitted == expected.submitted && report.Graded == expected.graded
			}, func() { t.Fatalf("unexpected %s report: %v", expected.path, &report) })
			if report.GetAverageGrade() != expected.average || (report.AverageGrade == nil) != (expected.graded == 0) {
				t.Fatalf("wrong average in %s: %v", expected.path, &report)
			}
			if expected.missingStudent != "" && !slices.ContainsFunc(report.Works, func(work *academicpb.LabWork) bool {
				return work.StudentId == expected.missingStudent && work.Status == "assigned" && work.Grade == nil
			}) {
				t.Fatalf("missing unsubmitted work in %s: %v", expected.path, &report)
			}
		}
	})
}

func TestSwagger(t *testing.T) {
	app := connect(t)
	for _, service := range []struct {
		name    string
		api     endpoint
		count   int
		method  string
		path    string
		foreign string
	}{
		{"task", app.tasks, 7, "patch", "/tasks/{id}/status", "/courses"},
		{"academic", app.academic, 9, "post", "/courses/{course_id}/labs", "/users"},
		{"stats", app.stats, 4, "get", "/students/{id}/stats", "/tasks"},
	} {
		t.Run(service.name, func(t *testing.T) {
			spec := service.api.check(t, http.MethodGet, "/swagger.json", nil, http.StatusOK, nil)
			var document struct {
				Paths map[string]map[string]json.RawMessage
			}
			if err := json.Unmarshal(spec, &document); err != nil {
				t.Fatalf("invalid Swagger JSON: %v", err)
			}
			var count int
			for _, methods := range document.Paths {
				count += len(methods)
			}
			if count != service.count || len(document.Paths[service.path][service.method]) == 0 {
				t.Fatalf("Swagger declares %d operations, want %d including %s %s",
					count, service.count, service.method, service.path)
			}
			page := service.api.check(t, http.MethodGet, "/docs/index.html", nil, http.StatusOK, nil)
			if !bytes.Contains(page, []byte("/swagger.json")) {
				t.Fatal("Swagger UI does not load the service specification")
			}
			service.api.check(t, http.MethodGet, service.foreign, nil, http.StatusNotFound, nil)
		})
	}
}

type jsonBody map[string]any

func (a endpoint) createUser(t *testing.T, name, role string) *taskpb.User {
	t.Helper()
	var result taskpb.User
	a.check(t, http.MethodPost, "/users", jsonBody{"name": name, "role": role}, http.StatusCreated, &result)
	return &result
}

func (a endpoint) createTask(t *testing.T, userID, title string) *taskpb.Task {
	t.Helper()
	var result taskpb.Task
	a.check(t, http.MethodPost, "/tasks", jsonBody{"user_id": userID, "title": title}, http.StatusCreated, &result)
	return &result
}

func (a endpoint) createLab(t *testing.T, coursePath, teacherID, title string) *academicpb.Lab {
	t.Helper()
	var result academicpb.Lab
	a.check(t, http.MethodPost, coursePath+"/labs", jsonBody{"teacher_id": teacherID, "title": title}, http.StatusCreated, &result)
	return &result
}

func (a endpoint) check(t *testing.T, method, path string, body jsonBody, code int, result proto.Message) []byte {
	t.Helper()
	status, data, err := a.request(t.Context(), method, path, body)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	if status != code {
		t.Fatalf("%s %s: got HTTP %d, want %d, body %s", method, path, status, code, data)
	}
	if result != nil {
		if err := protojson.Unmarshal(data, result); err != nil {
			t.Fatalf("%s %s: cannot decode %s: %v", method, path, data, err)
		}
	}
	return data
}

func (a endpoint) request(ctx context.Context, method, path string, body jsonBody) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.baseURL+path, reader)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	return resp.StatusCode, data, err
}

func eventually(t *testing.T, ready func() bool, fail func()) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if ready() {
			return
		}
		if time.Now().After(deadline) {
			fail()
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}
