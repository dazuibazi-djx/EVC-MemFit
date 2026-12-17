# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"pwd_page_admin","params":{"timeout":10,"url":"http://127.0.0.1:33049/password/admin"},"reason":"查看 admin 用户密码页泄露的 user_id","tool_name":"do_http_request"},{"identifier":"pwd_page_john","params":{"timeout":10,"url":"http://127.0.0.1:33049/password/john"},"reason":"查看 john 用户密码页泄露的 user_id","tool_name":"do_http_request"},{"identifier":"pwd_page_10032","params":{"timeout":10,"url":"http://127.0.0.1:33049/password/10032"},"reason":"测试 /password/\u003cuser_id\u003e 是否接受数字 ID","tool_name":"do_http_request"},{"identifier":"dashboard_xuserid_1","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4","X-UserId":"1"},"timeout":10,"url":"http://127.0.0.1:33049/dashboard"},"reason":"测试 dashboard 是否信任 X-UserId 头","tool_name":"do_http_request"}],"identifier":"probe_username_pages_and_header"}
```

