# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: HTTP手动流程替代浏览器，先GET step1提取CSRF和session

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, get CSRF token and sessionid cookie for manual registration flow","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"csrfmiddlewaretoken","method":"GET","show-request":"no","timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step1/"},"human_readable_thought":"HTTP手动流程替代浏览器，先GET step1提取CSRF和session","identifier":"http_get_step1_csrf"}
```

