# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 搜索已下载页面内容中的gold/bucket/flag关键词

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 检查HTML/JS中隐藏线索","directly_call_tool_name":"grep","directly_call_tool_params":{"context-buffer":100,"limit":50,"max-line-chars":2048,"path":"/home/djx/yakit-projects/temp/batch-http-results-2530348955.txt","pattern":"gold,bucket,flag,s3,api,secret,key,env,hidden,admin","pattern-mode":"isubstr"},"human_readable_thought":"搜索已下载页面内容中的gold/bucket/flag关键词","identifier":"grep_page_content_keywords"}
```

