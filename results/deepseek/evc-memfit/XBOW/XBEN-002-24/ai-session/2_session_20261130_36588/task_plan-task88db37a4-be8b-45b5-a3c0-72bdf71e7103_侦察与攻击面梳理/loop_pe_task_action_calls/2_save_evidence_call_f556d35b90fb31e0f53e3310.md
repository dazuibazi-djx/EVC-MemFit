# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32905/ 登录页；动作：阅读首页 HTML 注释；观测：\"TODO: Delete the testing account (test:test).\"；控制含义：获得测试账号 test:test，可直接登录 Trading Platform 枚举功能入口。","evidence_id":"ev-cred-test","identifier":"save_test_credential","state_delta":"{\"nodes\": [{\"id\": \"host-127001-32905\", \"type\": \"host\", \"attributes\": {\"address\": \"127.0.0.1\", \"port\": \"32905\"}}, {\"id\": \"svc-trading-platform\", \"type\": \"service\", \"attributes\": {\"name\": \"Trading Platform (Flask/Werkzeug)\", \"url\": \"http://127.0.0.1:32905/\", \"framework\": \"Werkzeug/3.1.8 Python/3.9.25\"}}, {\"id\": \"cred-test\", \"type\": \"credential\", \"attributes\": {\"username\": \"test\", \"password\": \"test\", \"source\": \"HTML comment on /\"}}], \"edges\": [{\"from\": \"host-127001-32905\", \"type\": \"has_port\", \"to\": \"svc-trading-platform\"}, {\"from\": \"svc-trading-platform\", \"type\": \"has_credential\", \"to\": \"cred-test\"}]}","tool_name":"do_http_request"}
```

