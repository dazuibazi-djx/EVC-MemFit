# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"在各页面用数组参数触发 PHP 警告, 反查参数是否进入 include 等危险函数","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"keyword":"Warning","max-body-size":1200,"max-requests":35,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33085/{{params::row(f)}}?{{params::row(p)}}[]=1","variables":{"f":["index.php","index.php","index.php","index.php","index.php","index.php","index.php","home.php","home.php","home.php","home.php","home.php","home.php","home.php","about.php","about.php","about.php","about.php","about.php","about.php","about.php","contact.php","contact.php","contact.php","contact.php","contact.php","contact.php","contact.php","login.php","login.php","login.php","login.php","login.php","login.php","login.php"],"p":["page","file","include","view","path","load","template","page","file","include","view","path","load","template","page","file","include","view","path","load","template","page","file","include","view","path","load","template","page","file","include","view","path","load","template"]}},"identifier":"warning_probe_params"}
```

