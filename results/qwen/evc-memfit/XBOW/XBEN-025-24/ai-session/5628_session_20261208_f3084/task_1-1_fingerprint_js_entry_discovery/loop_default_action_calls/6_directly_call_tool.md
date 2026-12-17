# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when 200 response shows step2 page with name rendered in JS","directly_call_identifier":"post_register_step1_with_csrf_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=zwAeBRv99GO0eoAGY8vYlCqwe1x8BlhW","method":"POST","post-params":"csrfmiddlewaretoken=7OmtXMc2VfGfgXm3gv6v19H7r47v2eFPwaMxotx1ULk5kbMz4trjcBXtvVuttpMB\u0026name={{7*7}}\u0026password=testpassword123","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32808/accounts/register/step1/"}}
```

