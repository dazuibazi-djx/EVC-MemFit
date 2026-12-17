# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 尝试处方类CTF常见凭据并探测prescriptions路径是否需认证

## Params

```json
{"@action":"tool_compose","human_readable_thought":"尝试处方类CTF常见凭据并探测prescriptions路径是否需认证","identifier":"more_creds_and_pres_probe","tool_compose_payload":"[{\"call_id\":\"login_doctor\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login doctor/doctor123 医疗系统常见凭据\",\"depends_on\":[]},{\"call_id\":\"login_patient\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login patient/password 患者角色凭据\",\"depends_on\":[]},{\"call_id\":\"get_pres_noauth\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /prescriptions/ 无认证探测是否返回数据\",\"depends_on\":[]},{\"call_id\":\"login_numeric\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login 1/1 数字用户ID作为凭据\",\"depends_on\":[]},{\"call_id\":\"login_admin1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login admin/1 极短密码\",\"depends_on\":[]}]"}
```

