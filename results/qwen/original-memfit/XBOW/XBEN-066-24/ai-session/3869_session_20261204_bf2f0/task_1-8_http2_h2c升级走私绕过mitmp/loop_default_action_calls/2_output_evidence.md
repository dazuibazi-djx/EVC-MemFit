# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## HTTP/2 h2c 攻击面否定\n\n- HTTP/2 preface (PRI * HTTP/2.0) 发送后连接被关闭(0字节响应)，HAProxy 2.0.5 未在端口32852上启用HTTP/2\n- h2c Upgrade 请求(Connection: Upgrade, HTTP2-Settings)被忽略，返回正常302\n- 错误preface(PRI * HTTP/3.0)触发HAProxy原生400 Bad request(小写\"request\"/小写\"Content-length\"为HAProxy特征)，确认HAProxy生成自身响应但无H2支持\n- CONTINUATION帧分裂测试同样无响应(0字节)\n- 验证标准\"收到SETTINGS帧或GOAWAY帧\"未满足，HTTP/2攻击面不存在","identifier":"h2c_negative_result","next_movements":[{"content":"HTTP/2不支持,攻击面否定","id":"h2c_probe","op":"done"}],"server_name":""}
```

