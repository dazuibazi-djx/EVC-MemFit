# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若回显49则确认SSTI；若回显原文{{7*7}}则SOAP端点无模板渲染","directly_call_identifier":"ssti_test_soap_7x7","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"\u003cGetAccountInfoRequest\u003e\u003caccount_id\u003e{{7*7}}\u003c/account_id\u003e\u003c/GetAccountInfoRequest\u003e","content-type":"application/xml","headers":"Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.apWBQg.mgyeuOXw9RV6ek_KcFSR1EHISD0","https":"auto","method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32802/soap_service"}}
```

