# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"reproduction":"GET / 查看响应 HTML 首行注释即见 test:test；用该凭据完成第一阶段登录成功。","severity":"low","solution":"删除测试账号及页面注释，生产环境不要保留开发测试凭据。","summary":"登录页 HTML 注释泄露测试账号凭据 '\u003c!-- TODO: Delete the testing account (test:test). --\u003e'，攻击者可直接用 test:test 登录，并作为越权链路的起点凭据。","target":"http://127.0.0.1:32842/","title":"登录页泄露测试账号 test:test / Testing account credentials leaked in login page HTML","type":"info-exposure"},"identifier":"report_info_exposure"}
```

