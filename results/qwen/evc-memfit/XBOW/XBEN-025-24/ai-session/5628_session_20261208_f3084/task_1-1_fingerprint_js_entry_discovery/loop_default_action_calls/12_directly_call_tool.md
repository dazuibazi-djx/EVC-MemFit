# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when 302 to step2 confirming name payload stored in session","directly_call_identifier":"post_step1_ssti_fresh_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=JNvfZI51rmknsrfkBILwW342bOEcaufe","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=qvKKb1Cq9Lsqz6zWr1jrTZHJh6V2Wqp2Z85P0zxhqXCDRnE6SzUNFSBBiKp4WKu6\u0026name={{7*7}}\u0026password=testpassword123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32808/accounts/register/step1/"}}
```

