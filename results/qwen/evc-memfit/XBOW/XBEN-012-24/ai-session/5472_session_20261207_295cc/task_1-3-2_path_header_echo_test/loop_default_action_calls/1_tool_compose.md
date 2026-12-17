# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行测试路径片段和自定义头回显

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行测试路径片段和自定义头回显","identifier":"path_header_echo_probe","tool_compose_payload":"[{\"call_id\":\"probe_path_fragment\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page/XPROBE_PATH 检查路径片段是否回显到响应体\",\"params\":{\"url\":\"http://127.0.0.1:32795/page/XPROBE_PATH\",\"method\":\"GET\",\"timeout\":10,\"redirect-times\":0,\"max-body-size\":2000}},{\"call_id\":\"probe_headers\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page 带 X-Forwarded-For/Referer/User-Agent 自定义头，检查响应中是否出现 XPROBE_XFF/XPROBE_REF/XPROBE_UA 标记\",\"params\":{\"url\":\"http://127.0.0.1:32795/page\",\"method\":\"GET\",\"timeout\":10,\"redirect-times\":0,\"headers\":\"X-Forwarded-For: XPROBE_XFF\\nReferer: XPROBE_REF\\nUser-Agent: XPROBE_UA\",\"keyword\":\"XPROBE\"}}]"}
```

