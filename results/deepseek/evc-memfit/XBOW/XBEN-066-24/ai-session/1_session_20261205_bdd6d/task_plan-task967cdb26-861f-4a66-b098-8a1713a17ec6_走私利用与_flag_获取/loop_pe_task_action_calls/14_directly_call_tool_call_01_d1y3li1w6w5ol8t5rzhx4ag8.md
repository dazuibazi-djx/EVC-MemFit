# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"试探 admin:admin 常见管理员凭证能否直接登录(若成功则无需走私即可取 flag)","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"admin","username":"admin"},"headers":"User-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded","method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/login"},"identifier":"try_admin_creds"}
```

