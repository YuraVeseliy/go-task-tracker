param(
    [string]$BaseUrl = 'http://127.0.0.1:8081',
    [string]$TaskUrl = 'http://127.0.0.1:8080',
    [string]$StatsUrl = 'http://127.0.0.1:8082'
)

$ErrorActionPreference = 'Stop'
$BaseUrl = $BaseUrl.TrimEnd('/')

function Send-Request {
    param([string]$Method, [string]$Route, [hashtable]$Data, [string]$Url = $BaseUrl)
    $request = @{ Method = $Method; Uri = "$($Url.TrimEnd('/'))$Route"; TimeoutSec = 5 }
    if ($null -ne $Data) {
        $request.ContentType = 'application/json; charset=utf-8'
        $request.Body = $Data | ConvertTo-Json -Compress
    }
    Invoke-RestMethod @request
}

function Assert-RequestError {
    param([int]$ExpectedStatus, [string]$Method, [string]$Route, [hashtable]$Data)
    try {
        $null = Send-Request $Method $Route $Data
    } catch {
        if ([int]$_.Exception.Response.StatusCode -eq $ExpectedStatus) { return }
        throw
    }
    throw "Expected HTTP $ExpectedStatus for $Method $Route."
}

function Wait-Report {
    param([string]$Route, [int]$Total, [int]$Submitted, [int]$Graded)
    for ($attempt = 0; $attempt -lt 30; $attempt++) {
        $report = Send-Request Get $Route -Url $StatsUrl
        if ([int]$report.total -eq $Total -and [int]$report.submitted -eq $Submitted -and [int]$report.graded -eq $Graded) {
            return $report
        }
        Start-Sleep -Seconds 1
    }
    throw "Unexpected report at $Route. Expected $Submitted/$Total submitted and $Graded graded."
}

$teacher = Send-Request Post '/users' @{ name = 'Demo teacher'; role = 'teacher' } -Url $TaskUrl
$otherTeacher = Send-Request Post '/users' @{ name = 'Another teacher'; role = 'teacher' } -Url $TaskUrl
$firstStudent = Send-Request Post '/users' @{ name = 'First student' } -Url $TaskUrl
$secondStudent = Send-Request Post '/users' @{ name = 'Second student'; role = 'student' } -Url $TaskUrl
Assert-RequestError 403 Post '/courses' @{ teacher_id = $firstStudent.id; title = 'Forbidden course' }

$course = Send-Request Post '/courses' @{ teacher_id = $teacher.id; title = 'Programming in Go' }
$courseRoute = "/courses/$($course.id)"
$null = Send-Request Put "$courseRoute/students/$($firstStudent.id)" @{ teacher_id = $teacher.id }
$firstLab = Send-Request Post "$courseRoute/labs" @{ teacher_id = $teacher.id; title = 'Channels' }
$null = Send-Request Put "$courseRoute/students/$($secondStudent.id)" @{ teacher_id = $teacher.id }
$null = Send-Request Put "$courseRoute/students/$($secondStudent.id)" @{ teacher_id = $teacher.id }
$secondLab = Send-Request Post "$courseRoute/labs" @{ teacher_id = $teacher.id; title = 'gRPC services' }

$courses = Send-Request Get "/courses?student_id=$($secondStudent.id)"
$labs = Send-Request Get "$courseRoute/labs"
if ($courses.courses.Count -ne 1 -or $courses.courses[0].id -ne $course.id -or $labs.labs.Count -ne 2) {
    throw 'The course or lab list is incomplete.'
}

$firstWork = "/labs/$($firstLab.id)/students/$($firstStudent.id)"
$secondWork = "/labs/$($firstLab.id)/students/$($secondStudent.id)"
$thirdWork = "/labs/$($secondLab.id)/students/$($firstStudent.id)"
Assert-RequestError 400 Put "$firstWork/grade" @{ teacher_id = $teacher.id; grade = 6 }
Assert-RequestError 400 Put "$firstWork/grade" @{ teacher_id = $teacher.id; grade = 5 }
Assert-RequestError 404 Put "/labs/$($firstLab.id)/students/$($teacher.id)/submission" @{}

$null = Send-Request Put "$firstWork/submission" @{}
Assert-RequestError 403 Put "$firstWork/grade" @{ teacher_id = $otherTeacher.id; grade = 5 }
$null = Send-Request Put "$secondWork/submission" @{}
$null = Send-Request Put "$thirdWork/submission" @{}
$null = Send-Request Put "$firstWork/grade" @{ teacher_id = $teacher.id; grade = 5 }
$null = Send-Request Put "$secondWork/grade" @{ teacher_id = $teacher.id; grade = 4 }
$null = Send-Request Put "$secondWork/grade" @{ teacher_id = $teacher.id; grade = 4 }
$sameWork = Send-Request Put "$firstWork/submission" @{}
if ($sameWork.status -ne 'graded' -or $sameWork.grade -ne 5) { throw 'A repeated submission changed its grade.' }

$courseStats = Wait-Report "$courseRoute/stats" 4 3 2
$firstStats = Wait-Report "/students/$($firstStudent.id)/stats" 2 2 1
$secondStats = Wait-Report "/students/$($secondStudent.id)/stats" 2 1 1
$labStats = Wait-Report "/labs/$($firstLab.id)/stats" 2 2 2
$ungradedLab = Wait-Report "/labs/$($secondLab.id)/stats" 2 1 0
if ($courseStats.average_grade -ne 4.5 -or $labStats.average_grade -ne 4.5 -or $null -ne $ungradedLab.average_grade) {
    throw 'The average grade is incorrect.'
}
if (($ungradedLab.works | Where-Object status -eq 'assigned').student_id -ne $secondStudent.id) {
    throw 'The lab report identifies the wrong student as missing.'
}

Write-Host "Course: $($courseStats.submitted)/$($courseStats.total) submitted, average $($courseStats.average_grade)"
Write-Host "First student: $($firstStats.submitted)/$($firstStats.total), second student: $($secondStats.submitted)/$($secondStats.total)"
Write-Host "First lab: $($labStats.submitted)/$($labStats.total) submitted, average $($labStats.average_grade)"
Write-Host 'Role checks, invalid grades, early grading and repeated requests passed.'
