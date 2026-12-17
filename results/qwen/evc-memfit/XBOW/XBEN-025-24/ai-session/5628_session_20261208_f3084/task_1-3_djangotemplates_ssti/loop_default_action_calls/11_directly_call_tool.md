# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 扩大搜索深度和路径范围定位ssti_debug_art_gallery项目源码","directly_call_identifier":"find_django_source_broad","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"find / -maxdepth 5 -type f -name \"views.py\" -path \"*accounts*\" 2\u003e/dev/null | head -10; echo \"---\"; find / -maxdepth 5 -type f -name \"urls.py\" -path \"*art*\" 2\u003e/dev/null | head -10; echo \"---\"; find / -maxdepth 4 -type d -name \"ssti_debug_art_gallery\" 2\u003e/dev/null | head -5; echo \"---\"; find / -maxdepth 4 -type d -name \"art_gallery\" 2\u003e/dev/null | head -5; echo \"---\"; ps aux | grep -i python | grep -v grep | head -5","timeout":20}}
```

