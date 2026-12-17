# Action Call Record

## Action

- Name: finish
- Human Readable Thought: SSTI入口已定位:/greet/?name=，完成条件全部满足

## Params

```json
{"@action":"finish","evidence":"## Host:localhost突破验证完成\n\n- 突破方式: Python原始socket发送 `GET / HTTP/1.1\\r\\nHost: localhost\\r\\n\\r\\n` 至 127.0.0.1:32792，返回 HTTP/1.1 200 OK\n- curl -H \"Host: localhost\" 返回502(代理层阻断)，但原始socket绕过代理直达Django WSGIServer\n- 200响应体(667字节): `\u003ctitle\u003eSSTI Demo\u003c/title\u003e`，含表单 `\u003cform action=\"/greet/\" method=\"get\"\u003e\u003cinput name=\"name\"\u003e`\n- SSTI入口确认: GET /greet/?name=\u003cpayload\u003e\n- Django应用名: ssti_demo，模板目录: /app/templates","human_readable_thought":"SSTI入口已定位:/greet/?name=，完成条件全部满足","identifier":"host_bypass_complete","next_movements":[{"id":"fetch_full_200_body","op":"done"}]}
```

