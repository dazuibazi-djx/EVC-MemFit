# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 5种扩展探测均无差异，继续端口扫描和虚拟主机探测

## Params

```json
{"@action":"tool_compose","human_readable_thought":"5种扩展探测均无差异，继续端口扫描和虚拟主机探测","identifier":"port_scan_vhost_probe","next_movements":[{"content":"端口扫描与虚拟主机探测完成后收口当前子任务","id":"extend_probe_done","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"port_scan\",\"tool_name\":\"scan_port\",\"call_intent\":\"扫描127.0.0.1常见端口(3306/8080/8443/9090/3000/6379/27017/5432/22)发现同机其他服务，可能flag在其他服务的数据库中\",\"depends_on\":[],\"allow_failure\":false},{\"call_id\":\"vhost_localhost\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / with Host: localhost 观察是否返回不同虚拟主机内容\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"vhost_ctf\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / with Host: ctf 观察是否有CTF专用虚拟主机\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"vhost_flag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / with Host: flag 观察是否有flag专用虚拟主机\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"vhost_admin\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / with Host: admin 观察是否有admin虚拟主机\",\"depends_on\":[],\"allow_failure\":true}]"}
```

