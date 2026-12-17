# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 读取容器内secret.txt获取flag","directly_call_identifier":"docker_read_secret_txt","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec 72278ebf6609 cat /python-docker/secret.txt \u0026\u0026 echo '---' \u0026\u0026 docker exec 72278ebf6609 cat /python-docker/constants.py | head -50","timeout":10}}
```

