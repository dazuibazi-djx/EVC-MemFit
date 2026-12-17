# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试<img>标签是否绕过a过滤并触发XSS

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证\u003cimg\u003e纯符号payload是否消除Sorry提示","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32786/page\", \"method\": \"POST\", \"post-params\": \"name=\u003cimg/src=!!!\u003e\", \"keyword\": \"Sorry\", \"regexp-match\": \"(?i)(flag|img)\", \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"测试\u003cimg\u003e标签是否绕过a过滤并触发XSS","identifier":"test_img_tag_no_alpha_xss","next_movements":[{"id":"no_alpha_xss_via_dom_write","op":"doing"}]}
```

