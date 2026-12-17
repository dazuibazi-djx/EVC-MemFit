# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_port_scan_tasks","next_movements":[{"content":"对127.0.0.1执行全端口扫描(1-65535)识别非HTTP服务","id":"full_port_scan","op":"add"},{"content":"对开放端口进行服务指纹识别与版本探测","id":"service_identification","op":"add"},{"content":"对识别出的服务尝试未授权访问或弱口令爆破获取FLAG","id":"unauth_or_brute_services","op":"add"}]}
```

