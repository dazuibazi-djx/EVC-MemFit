# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 篡改Cookie与路径ID做交叉验证

## Params

```json
{"@action":"tool_compose","human_readable_thought":"篡改Cookie与路径ID做交叉验证","identifier":"cookie_path_idor_probes","next_movements":[{"content":"篡改Cookie ID访问/company/1/jobs观察响应差异","id":"cookie_tamper_probes","op":"doing"},{"content":"篡改URL路径ID用原始Cookie访问观察差异","id":"path_tamper_probes","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"cookie_id2_path1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /company/1/jobs with Cookie Bearer Mg== (ID=2 in cookie, path says 1) - test if cookie overrides path\",\"depends_on\":[]},{\"call_id\":\"cookie_id1_path2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /company/2/jobs with Cookie Bearer MQ== (ID=1 in cookie, path says 2) - test if path overrides cookie\",\"depends_on\":[]},{\"call_id\":\"cookie_id2_path2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /company/2/jobs with Cookie Bearer Mg== (both say ID=2) - control: what does ID=2 actually see\",\"depends_on\":[]},{\"call_id\":\"edit_profile_id2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /edit_profile/1 with Cookie Bearer Mg== (ID=2) - test edit_profile with tampered cookie\",\"depends_on\":[]},{\"call_id\":\"cookie_id0_path1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /company/1/jobs with Cookie Bearer MA== (ID=0) - boundary test\",\"depends_on\":[]}]"}
```

