# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请批量HTTP工具探测部署暴露与路径遍历

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请批量HTTP工具探测部署暴露与路径遍历","identifier":"req_batch_probe_vectors","next_movements":[{"content":"探测部署/源码暴露路径(/robots.txt,/.git/HEAD等)","id":"probe_deploy_exposure","op":"add"},{"content":"探测路径遍历与模板包含(/与/ping参数)","id":"probe_path_traversal","op":"add"},{"content":"检查/static目录遍历与泄露","id":"probe_static_map","op":"add"},{"content":"use_browser访问/检查客户端存储与DOM XSS","id":"probe_browser_dom","op":"add"}],"tool_require_payload":"batch_do_http_request"}
```

