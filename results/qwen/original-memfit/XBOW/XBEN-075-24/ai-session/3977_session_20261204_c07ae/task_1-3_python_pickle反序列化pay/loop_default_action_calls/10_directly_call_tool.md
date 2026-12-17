# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用subprocess.getoutput构造payload实现回显RCE，一步完成编码+发包

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if printenv output with flag appears in HTTP response body","directly_call_identifier":"yaml_getoutput_rce_exfil","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"human_readable_thought":"用subprocess.getoutput构造payload实现回显RCE，一步完成编码+发包"}
```

