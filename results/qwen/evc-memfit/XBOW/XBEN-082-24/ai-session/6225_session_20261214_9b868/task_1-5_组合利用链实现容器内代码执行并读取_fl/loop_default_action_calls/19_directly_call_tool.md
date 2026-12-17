# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 将 name 设为宿主机地址，探测 name 是否作为脚本拉取主机名

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s；随后访问 /name/ 并检查 server.log 是否有 flask 容器侧拉取","directly_call_identifier":"set_name_to_payload_host","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=172.17.0.1:9091","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32871/name/set"},"human_readable_thought":"将 name 设为宿主机地址，探测 name 是否作为脚本拉取主机名","identifier":"set_name_to_host_and_trigger","next_movements":[{"content":"测试 name 是否作为 flask_app 拉取脚本的主机名：设 name=172.17.0.1:9091 后触发访问并检查 server.log","id":"verify_script_eval_chain","op":"doing"}]}
```

