# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"list_workdir","params":{"command":"pwd; ls -la; ls -la .. 2\u003e/dev/null | head -40"},"reason":"查看工作目录是否有挑战源码","tool_name":"bash"},{"identifier":"find_app_py","params":{"command":"find '/home/djx/Agent/graduation project' -maxdepth 6 -name 'app.py' -not -path '*/site-packages/*' 2\u003e/dev/null | head -20"},"reason":"在项目目录内查找挑战 app.py","tool_name":"bash"},{"identifier":"check_docker","params":{"command":"docker ps --format '{{.ID}} {{.Image}} {{.Ports}} {{.Names}}' 2\u003e\u00261 | head -20"},"reason":"确认目标容器是否可见","tool_name":"bash"}],"identifier":"local_source_recon"}
```

