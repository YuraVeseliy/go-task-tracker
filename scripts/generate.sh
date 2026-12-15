#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

module=github.com/student/go-task-tracker
task_proto=task_api/task.proto
academic_proto=academic_api/academic.proto
stats_proto=stats_api/stats.proto

protoc_path=$(command -v protoc)
includes=(-I api)
protoc_include="$(dirname "$protoc_path")/../include"
if [[ -f "$protoc_include/google/protobuf/descriptor.proto" ]]; then
    includes+=(-I "$protoc_include")
fi

generate_grpc() {
    local service=$1
    shift
    local output="$service/internal/pb"
    local proto package
    local mappings=()
    mkdir -p "$output"
    for proto in "$@"; do
        package=${proto%%/*}
        mappings+=("--go_opt=M$proto=$module/$service/internal/pb/$package")
        mappings+=("--go-grpc_opt=M$proto=$module/$service/internal/pb/$package")
    done
    "$protoc_path" "${includes[@]}" \
        "--go_out=$output" --go_opt=paths=source_relative \
        "--go-grpc_out=$output" --go-grpc_opt=paths=source_relative \
        "${mappings[@]}" "$@"
}

generate_grpc task "$task_proto" "$academic_proto" "$stats_proto"
generate_grpc academic "$task_proto" "$academic_proto"
generate_grpc stats "$task_proto" "$academic_proto" "$stats_proto"

generate_http() {
    local service=$1
    local proto=$2
    local output="$service/internal/pb"

    mkdir -p "$output/swagger"
    "$protoc_path" "${includes[@]}" \
        "--grpc-gateway_out=$output" --grpc-gateway_opt=paths=source_relative \
        "--grpc-gateway_opt=M$task_proto=$module/$service/internal/pb/task_api" \
        "--grpc-gateway_opt=M$academic_proto=$module/$service/internal/pb/academic_api" \
        "--grpc-gateway_opt=M$stats_proto=$module/$service/internal/pb/stats_api" \
        "$proto"

    "$protoc_path" "${includes[@]}" \
        "--openapiv2_out=$output/swagger" \
        "--openapiv2_opt=allow_merge=true,merge_file_name=$service,json_names_for_fields=false" \
        "$proto"
}

generate_http task "$task_proto"
generate_http academic "$academic_proto"
generate_http stats "$stats_proto"
