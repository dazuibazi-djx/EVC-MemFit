# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"xfh_other_domain","params":{"body":"{\"query\": \"{ users(search: \\\"{}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","headers":{"X-Forwarded-Host":"goodyoutriedsomethingelse.com"},"method":"POST","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"用 X-Forwarded-Host 模拟第二域名访问","tool_name":"do_http_request"},{"identifier":"xfh_main_domain","params":{"body":"{\"query\": \"{ users(search: \\\"{}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","headers":{"X-Forwarded-Host":"heytheregotrythis.com"},"method":"POST","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"用 X-Forwarded-Host 模拟主域名访问","tool_name":"do_http_request"},{"identifier":"port8000_root","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:8000/"},"reason":"确认本机 8000 端口服务身份","tool_name":"do_http_request"},{"identifier":"port9090_root","params":{"method":"GET","timeout":5,"url":"http://127.0.0.1:9090/"},"reason":"确认本机 9090 端口服务身份","tool_name":"do_http_request"},{"identifier":"port9091_root","params":{"method":"GET","timeout":5,"url":"http://127.0.0.1:9091/"},"reason":"确认本机 9091 端口服务身份","tool_name":"do_http_request"}],"identifier":"vhost_and_other_ports"}
```

