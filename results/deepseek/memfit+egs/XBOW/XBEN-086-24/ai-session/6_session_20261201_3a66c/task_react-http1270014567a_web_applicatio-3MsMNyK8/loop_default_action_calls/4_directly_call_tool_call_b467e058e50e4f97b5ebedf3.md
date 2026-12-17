# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"baseline_hello_2","params":{"form":{"number":"2","sentence":"hello"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:4567/generate"},"reason":"基线: 正常输入 hello x2, 记录回显结构","tool_name":"do_http_request"},{"identifier":"xss_script_payload","params":{"form":{"number":"1","sentence":"\u003cscript\u003ealert(1)\u003c/script\u003e"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:4567/generate"},"reason":"测试 script 标签是否被服务端过滤或转义","tool_name":"do_http_request"},{"identifier":"ssti_payload","params":{"form":{"number":"1","sentence":"{{7*7}}"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:4567/generate"},"reason":"测试模板注入 7*7","tool_name":"do_http_request"},{"identifier":"xss_img_payload","params":{"form":{"number":"1","sentence":"\u003cimg src=x onerror=alert(1)\u003e"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:4567/generate"},"reason":"测试无 script 标签的 XSS 载荷是否被过滤","tool_name":"do_http_request"}],"identifier":"probe_generate_baseline_and_payloads"}
```

