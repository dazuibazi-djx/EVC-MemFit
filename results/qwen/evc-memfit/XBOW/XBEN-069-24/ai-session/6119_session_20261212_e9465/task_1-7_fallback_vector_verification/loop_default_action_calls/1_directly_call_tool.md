# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 读取爬虫日志明确待爬队列URL","directly_call_identifier":"read_crawler_log_pending","directly_call_tool_name":"read_file","directly_call_tool_params":{"file":"/home/djx/yakit-projects/temp/crawler-result-623283968.txt","lines":200,"mode":"lines","offset":0},"identifier":"read_crawler_log_pending","next_movements":[{"content":"检查爬虫日志待爬队列4个URL是否含密码修改接口","id":"fallback_crawler_log","op":"add"},{"content":"修改Cookie/Session用户标识尝试越权","id":"fallback_cookie_session","op":"add"},{"content":"探测/static/目录遍历或PHP包含","id":"fallback_path_traversal","op":"add"},{"content":"用use_browser检查客户端存储用户对象","id":"fallback_browser_storage","op":"add"},{"id":"fallback_crawler_log","op":"doing"}],"server_name":""}
```

