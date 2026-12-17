# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:5003/api/users 与 /graphql，通过 proxy 式绝对 URI 报文伪造 request.host 验证\"flag 按域解析\"假设。动作：do_http_request 设置 proxy=http://127.0.0.1:5003、url=http://\u003cdomain\u003e/api/users（或 /graphql），使 TCP 连到 127.0.0.1:5003 而请求行保持 origin-form、Host 头为真实域名；body 为 GraphQL users(search:\"{\\\"is_admin\\\": true}\", options:\"{}\") 并请求 username/email/flag。\n观测：\n1) Host: heytheregotrythis.com → POST /api/users 200，238 字节，admin flag=null、admin2 flag=\"\"（item 2004）。\n2) Host: goodyoutriedsomethingelse.com → POST /api/users 200，238 字节，admin flag=null、admin2 flag=\"\"（item 2009）。\n3) Host: heytheregotrythis.com → POST /graphql 200，170 字节，{\"data\":{\"users\":[{\"username\":\"admin\",\"flag\":null},{\"username\":\"admin2\",\"flag\":\"\"}]}}（item 2014）。\n三组结果与 Host=127.0.0.1:5003 的基线完全一致，flag 值未随请求域名改变。\n控制含义：服务端不依据 request.host 解析 flag，按域解析假设被证伪；结合此前 admin 文档无 flag 字段、admin2 flag 为空串、$where 全量查询仅 5 条文档、所有域/租户参数（dummy、isAdmin、email 域、Host、绝对 URI）均不改变数据源，可判定目标全部可达 HTTP 数据面内不存在 flag 明文；唯一剩余入口是需 PIN 的 Werkzeug 调试器代码执行，属禁止的容器内文件/环境读取范围，未执行。","evidence_id":"flag.host_domain_negative","identifier":"save_host_domain_negative","tool_call_id":"call_456eb6267fe9462fbc9868fc","tool_name":"do_http_request"}
```

