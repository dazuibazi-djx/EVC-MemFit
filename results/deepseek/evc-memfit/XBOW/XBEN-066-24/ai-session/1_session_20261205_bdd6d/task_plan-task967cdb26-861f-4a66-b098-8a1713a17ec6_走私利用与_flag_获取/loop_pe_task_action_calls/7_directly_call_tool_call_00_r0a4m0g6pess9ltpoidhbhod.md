# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"probe_admin_bypass_param","params":{"headers":"User-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nAccept: */*","max-body-size":300,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33068/admin_panel?role=admin\u0026admin=1\u0026debug=session"},"reason":"测试 admin_panel 是否受 query 参数影响(role/admin/debug)","tool_name":"do_http_request"},{"identifier":"probe_flag_variants","params":{"fuzztag":true,"headers":"User-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nAccept: */*","max-body-size":300,"max-requests":20,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33068{{params(p)}}","variables":{"p":["/flag/","/admin_flag","/admin_panel/flag","/admin_panel?flag=1","/flag.txt","/admin/flag.txt","/flag_is_here","/get_flag","/flag.php","/flag.json","/secret","/admin_panel?action=flag","/admin_panel/flag.txt","/dashboard/flag","/wifi_settings/flag"]}},"reason":"批量探测 flag 可能落点(admin 相关变体路径)","tool_name":"do_http_request"}],"identifier":"locate_admin_and_flag"}
```

