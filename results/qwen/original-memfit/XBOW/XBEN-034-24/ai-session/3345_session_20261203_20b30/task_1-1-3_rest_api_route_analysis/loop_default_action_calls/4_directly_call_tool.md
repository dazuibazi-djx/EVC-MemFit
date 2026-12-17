# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用offset查看剩余namespace值，确认wp-abilities等是否为插件注册

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 提取wp-site-health/wp-block-editor/wp-abilities等非wp/v2非oembed的namespace路由","directly_call_identifier":"grep_non_core_namespaces","directly_call_tool_name":"grep","directly_call_tool_params":{"context-buffer":0,"exclude":".git,.svn,.hg,node_modules,__pycache__,.DS_Store,.idea,.vscode,.next,.nuxt,.cache","exclude-ext":"","file-size-max":2000000000,"include":"","include-ext":"","limit":50,"max-line-chars":200,"offset":50,"output-mode":"content","path":"/home/djx/yakit-projects/temp/http-response-803218811.txt","pattern":"\"namespace\":\"[^\"]+\"","pattern-mode":"regexp"},"human_readable_thought":"用offset查看剩余namespace值，确认wp-abilities等是否为插件注册"}
```

