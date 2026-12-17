# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, write to /proc/self/cwd/static/css/ which is a symlink to process CWD; if that works then fetch source and dirlist via HTTP","directly_call_identifier":"exfil_via_proc_self_cwd","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":1,"delay-seconds":0.5,"https":"no","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":15}}
```

