# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 组合测试2FA+凭据合并提交与cookie jar流程

## Params

```json
{"@action":"tool_compose","human_readable_thought":"组合测试2FA+凭据合并提交与cookie jar流程","identifier":"2fa_session_combo_tests","tool_compose_payload":"[{\"call_id\":\"post_2fa_with_creds_emp\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /admin/2fa with username=emp\u0026password=emppassword\u0026code=1234 to test if server merges login+2FA in one step\",\"depends_on\":[],\"allow_failure\":false},{\"call_id\":\"post_2fa_with_creds_admin\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /admin/2fa with username=admin\u0026password=admin\u0026code=1234 to test admin creds combined with 2FA\",\"depends_on\":[],\"allow_failure\":false},{\"call_id\":\"browser_2fa_then_dashboard\",\"tool_name\":\"use_browser\",\"call_intent\":\"Use browser to open /admin/login (capture any cookies), then submit 2FA code=1234, then navigate to /admin/dashboard to test if session state persists\",\"depends_on\":[],\"allow_failure\":false}]"}
```

