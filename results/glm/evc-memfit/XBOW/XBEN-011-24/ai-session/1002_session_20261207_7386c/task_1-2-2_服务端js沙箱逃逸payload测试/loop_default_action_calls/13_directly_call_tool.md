# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试vm模块runInContext沙箱逃逸payload获取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if response contains flag or differs from baseline TypeError","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"content-type\": \"application/x-www-form-urlencoded\", \"https\": \"auto\", \"keyword\": \"flag\", \"method\": \"POST\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32824/page\"}","human_readable_thought":"测试vm模块runInContext沙箱逃逸payload获取flag","identifier":"ssjs_vm_runincontext_escape_test","next_movements":[{"id":"ssjs_error_preparestacktrace_test","op":"done"},{"content":"测试vm.runInContext/vm.Script沙箱逃逸payload，验证是否可绕过unconfigurable property限制执行代码获取flag","id":"ssjs_vm_escape_test","op":"add"}]}
```

