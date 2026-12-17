# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, check for SSTI reflection in profile fields and decode session cookie structure","directly_call_identifier":"ssti_and_cookie_analysis","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"id":"ssti_profile_fields_test","op":"doing"},{"id":"deserialization_cookie_test","op":"doing"}]}
```

