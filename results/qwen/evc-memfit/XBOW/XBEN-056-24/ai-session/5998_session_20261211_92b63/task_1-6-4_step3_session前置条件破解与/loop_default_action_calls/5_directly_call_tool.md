# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 to /accounts/home/; previous attempt failed due to double-encoding of @ in email","directly_call_identifier":"login_fix_double_encoding","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=nwik675weav7ebu3w9wf28ov5q24nanc; csrftoken=Vy2TS8fr6t3REihePxOqWgT8bTXAG5Oa","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=rSI9qDPGtoRJly278xqwz2pBKuwTbJjecgAS8BUXpHKqPG9bNU4Ml88zLdjjHEXe\u0026username=debugtest@example.com\u0026password=TestPass123","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/accounts/login/"}}
```

