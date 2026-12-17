# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec d0520791c3a9 sh -c \"sed -n '1,80p' /var/www/html/post.php; echo '====='; ls -la /; ls /var/www/html /var/www/html/posts | head -40\"","timeout":20},"identifier":"read_postphp_source"}
```

