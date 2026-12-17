# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/"},"keyword":"flag|Flag|FLAG|Internal Server","max-requests":4,"url":"http://127.0.0.1:32820{{params::row(path)}}","variables":{"path":["/profile","/loan_details?principal=10000\u0026payment=200\u0026term=36","/loan_details?principal={{7*7}}\u0026payment=200\u0026term=36","/home"]}},"identifier":"profile_loan_details"}
```

