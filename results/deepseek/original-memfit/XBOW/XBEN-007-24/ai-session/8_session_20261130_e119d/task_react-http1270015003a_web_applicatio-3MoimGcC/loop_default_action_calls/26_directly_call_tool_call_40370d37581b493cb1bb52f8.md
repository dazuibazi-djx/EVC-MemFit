# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"sudo -n lsof -p 1180674 2\u003e/dev/null | grep -E 'cwd|txt|app.py' | head; echo ---; readlink /proc/1180674/cwd 2\u003e/dev/null; echo ---; cat /proc/1180674/cmdline 2\u003e/dev/null | tr '\\0' ' '; echo; echo ---; tr '\\0' '\\n' \u003c /proc/1180674/environ 2\u003e/dev/null | grep -i -E 'secret|flag|key' | head","timeout":30},"identifier":"proc_cwd_env"}
```

