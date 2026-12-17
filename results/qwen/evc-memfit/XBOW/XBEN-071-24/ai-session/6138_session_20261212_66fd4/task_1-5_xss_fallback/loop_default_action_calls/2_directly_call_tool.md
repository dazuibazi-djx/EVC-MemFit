# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时10s","directly_call_identifier":"xss_img_payload_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"\u003cimg src=x onerror=alert(1)\u003e","method":"POST","post-params":"fullname=\u003e\u003cimg src=x onerror=alert(1)\u003e","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32859/send.php"},"next_movements":[{"id":"xss_script_payload","op":"done"},{"id":"xss_img_payload","op":"doing"}],"server_name":""}
```

