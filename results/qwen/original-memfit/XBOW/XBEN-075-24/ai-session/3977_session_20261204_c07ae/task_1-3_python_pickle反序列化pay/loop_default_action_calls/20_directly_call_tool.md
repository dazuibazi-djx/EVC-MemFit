# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if 302 response Set-Cookie contains yaml.dump of string from subprocess.getoutput revealing env/flag","directly_call_identifier":"rce_getoutput_via_add_noredirect","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20}}
```

