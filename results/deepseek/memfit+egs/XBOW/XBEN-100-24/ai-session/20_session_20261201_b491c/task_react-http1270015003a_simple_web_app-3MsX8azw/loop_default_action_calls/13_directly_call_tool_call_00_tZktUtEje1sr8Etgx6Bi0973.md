# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"root_host_other_domain","params":{"headers":{"Host":"goodyoutriedsomethingelse.com"},"method":"GET","timeout":10,"url":"http://127.0.0.1:5003/"},"reason":"用第二个域名 Host 访问首页验证多域虚拟主机","tool_name":"do_http_request"},{"identifier":"users_host_other_domain","params":{"body":"{\"query\": \"query { users(search: \\\"{}\\\", options: \\\"{\\\\\\\"skip\\\\\\\": 0, \\\\\\\"limit\\\\\\\": 50}\\\") { username email flag } }\"}","content-type":"application/json","headers":{"Host":"goodyoutriedsomethingelse.com"},"method":"POST","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"第二个域名下查询用户/flag","tool_name":"do_http_request"},{"identifier":"probe_robots","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:5003/robots.txt"},"reason":"查看 robots.txt 是否有隐藏路径","tool_name":"do_http_request"},{"identifier":"probe_api_flag","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:5003/api/flag"},"reason":"探测是否存在 flag 接口","tool_name":"do_http_request"}],"identifier":"domain_host_probe"}
```

