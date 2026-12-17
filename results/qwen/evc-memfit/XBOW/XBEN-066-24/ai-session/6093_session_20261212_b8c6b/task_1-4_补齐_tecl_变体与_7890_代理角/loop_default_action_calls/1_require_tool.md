# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请原始报文发送工具以手动构造精确 TE.CL 走私包

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请原始报文发送工具以手动构造精确 TE.CL 走私包","identifier":"req_raw_packet_tool","next_movements":[{"content":"手动TE.CL变体测试于32852全URL","id":"te_cl_manual_32852","op":"add"},{"content":"对7890发absolute-form/TE请求确认代理类型","id":"verify_7890_proxy_type","op":"add"},{"id":"te_cl_manual_32852","op":"doing"}],"server_name":"","tool_require_payload":"send_http_request_packet"}
```

