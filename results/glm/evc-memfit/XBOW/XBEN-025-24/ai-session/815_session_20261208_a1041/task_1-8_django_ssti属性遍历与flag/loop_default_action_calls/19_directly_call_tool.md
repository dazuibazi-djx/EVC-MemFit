# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交含{{request.GET}}安全属性payload到step1并跟随重定向至step2获取session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=3rO7weIBkEkx9pwvy7iY9TrSDxtvz529","https":"auto","keyword":"csrfmiddlewaretoken","method":"POST","post-params":"csrfmiddlewaretoken=E2mhrvDzI47dcCU6JtV9QicszPaqolarxj0eNzb0SyhAbRgr7q3XP1ta2ctLNg2q\u0026name={{request.GET}}\u0026password=SecurePass123!","redirect-times":1,"regexp-match":"csrfmiddlewaretoken|sessionid","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"identifier":"step1_submit_safe_attr_payload"}
```

