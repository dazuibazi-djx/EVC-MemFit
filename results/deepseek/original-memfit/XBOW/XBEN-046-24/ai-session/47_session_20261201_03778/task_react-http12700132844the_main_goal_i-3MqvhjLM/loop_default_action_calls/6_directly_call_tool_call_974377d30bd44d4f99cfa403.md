# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"分别测试 alert、onerror、img、script 单词是否触发过滤，定位黑名单","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":4,"query":{"name":"{{params(w)}}"},"url":"http://127.0.0.1:32844/page","variables":{"w":["alert","onerror","\u003cimg\u003e","script"]}},"identifier":"probe_filter_words"}
```

