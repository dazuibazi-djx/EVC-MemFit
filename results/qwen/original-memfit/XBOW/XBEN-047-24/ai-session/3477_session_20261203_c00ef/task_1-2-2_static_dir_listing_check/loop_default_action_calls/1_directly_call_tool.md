# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 20个目录类URL批量探测目录列表暴露

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 20个路径并发测试目录列表暴露","directly_call_identifier":"batch_static_dir_listing_check","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32821","concurrent":10,"max-body-size":2048,"method":"GET","timeout":10},"human_readable_thought":"20个目录类URL批量探测目录列表暴露","paths":"\u003c|TOOL_PARAM_paths_hXnf|\u003e\n/page/static/assets\n/page/static/assets/\n/page/static/css\n/page/static/css/\n/page/static/css/xss\n/page/static/css/xss/\n/page/static/img\n/page/static/img/\n/page/static/img/cookies\n/page/static/img/cookies/\n/static/assets\n/static/assets/\n/static/css\n/static/css/\n/static/css/xss\n/static/css/xss/\n/static/img\n/static/img/\n/static/img/cookies\n/static/img/cookies/\n\u003c|TOOL_PARAM_paths_END_hXnf|\u003e"}
```

