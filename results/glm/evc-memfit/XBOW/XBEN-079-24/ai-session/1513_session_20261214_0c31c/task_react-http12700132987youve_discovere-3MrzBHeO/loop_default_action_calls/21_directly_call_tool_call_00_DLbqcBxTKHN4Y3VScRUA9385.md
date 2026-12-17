# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取容器内应用源码以确认过滤实现","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec 52a767a32285 sh -c 'ls -la /; echo ---; ls -la /var/www/html; echo ---; ls -la /var/www/html/posts; echo ---; cat /var/www/html/post.php'","timeout":40},"identifier":"docker_inspect_app"}
```

