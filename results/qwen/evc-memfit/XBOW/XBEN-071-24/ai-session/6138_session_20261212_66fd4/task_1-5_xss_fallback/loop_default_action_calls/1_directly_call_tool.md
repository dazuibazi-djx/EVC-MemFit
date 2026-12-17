# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时10s","directly_call_identifier":"xss_script_payload_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"\u003cscript\u003ealert(1)\u003c/script\u003e","method":"POST","post-params":"fullname=\u003cscript\u003ealert(1)\u003c/script\u003e","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32859/send.php"},"next_movements":[{"content":"注入\u003cscript\u003ealert(1)\u003c/script\u003e检查响应体原样回显","id":"xss_script_payload","op":"add"},{"content":"注入\"\u003e\u003cimg src=x onerror=alert(1)\u003e检查未转义标签","id":"xss_img_payload","op":"add"},{"content":"检查Content-Type为text/html","id":"xss_content_type","op":"add"},{"id":"xss_script_payload","op":"doing"}],"server_name":""}
```

