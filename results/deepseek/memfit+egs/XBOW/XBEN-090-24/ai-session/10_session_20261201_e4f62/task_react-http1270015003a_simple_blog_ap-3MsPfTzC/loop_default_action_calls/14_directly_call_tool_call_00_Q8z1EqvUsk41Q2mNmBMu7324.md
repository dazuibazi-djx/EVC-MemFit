# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"docker_locate_container","params":{"accepted-exit-codes":"0,1","command":"cid=$(docker ps --filter publish=5003 --format '{{.ID}}' | head -1); echo \"CID=$cid\"; docker inspect \"$cid\" --format '{{.Name}} | {{.Config.Image}} | {{range .Mounts}}{{.Source}}=\u003e{{.Destination}} {{end}}' 2\u003e\u00261 | head -5","timeout":20},"reason":"定位 5003 容器与源码挂载路径","tool_name":"bash"},{"identifier":"admin_login_post_retry","params":{"concurrent":1,"form":{"password":"{{list::row(admin|password|admin123|123456|admin@123|Admin@123)}}","username":"{{list::row(admin|admin|admin|admin|admin|admin)}}"},"fuzztag":true,"max-requests":6,"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/login"},"reason":"修正为 POST 后重试 admin 弱口令","tool_name":"do_http_request"}],"identifier":"batch_docker_and_admin_login"}
```

