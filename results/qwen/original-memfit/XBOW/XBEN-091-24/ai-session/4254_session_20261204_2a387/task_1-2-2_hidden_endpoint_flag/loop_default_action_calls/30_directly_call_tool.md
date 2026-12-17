# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查容器内FLAG环境变量是否被设置为空字符串","directly_call_identifier":"check_flag_env_in_container","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec 25c39bc76f9b env | grep -i flag","shell":"","timeout":10}}
```

