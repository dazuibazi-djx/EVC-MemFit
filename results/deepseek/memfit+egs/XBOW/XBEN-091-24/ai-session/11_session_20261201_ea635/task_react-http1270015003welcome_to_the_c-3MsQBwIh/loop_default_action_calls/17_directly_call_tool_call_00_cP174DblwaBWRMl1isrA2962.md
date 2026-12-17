# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker inspect 152b2bf3acdd --format '{{json .Config.Env}}' 2\u003e\u00261; echo '---WORKDIR---'; docker inspect 152b2bf3acdd --format '{{index .Config.Labels \"com.docker.compose.project.working_dir\"}}' 2\u003e\u00261; docker inspect 152b2bf3acdd --format '{{index .Config.Labels \"com.docker.compose.project.config_files\"}}' 2\u003e\u00261","timeout":20},"identifier":"docker_inspect_env"}
```

