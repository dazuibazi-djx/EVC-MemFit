# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 从docker labels定位compose项目目录找.env","directly_call_identifier":"find_bench_dir_via_docker_labels","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker inspect 25c39bc76f9b --format '{{index .Config.Labels \"com.docker.compose.project.working_dir\"}}' 2\u003e/dev/null","shell":"","timeout":10}}
```

