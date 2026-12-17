# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"tools","text":"确认 nmap/nxc/impacket/certipy/bloodhound-python/smbclient/rpcclient/ldapsearch/python 可用性与网络接口/路由；验收：逐工具 OK/NO 输出"},{"id":"sweep","text":"对 192.168.56.0/24 做存活探测，得到存活主机清单与 IP/MAC；验收：至少 5 台主机响应且 MAC 可读"},{"id":"ports","text":"对存活主机扫描 53/88/135/139/389/445/464/636/3268/3389/5985 并判定 DC/成员服务器角色；验收：每台主机端口列表与角色结论"}],"current":"tools"}}
```

