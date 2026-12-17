# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 分析check.js实际stdout输出顺序，确认TypeError是startup阶段还是alert阶段产生","directly_call_identifier":"phantomjs_stdout_order_analysis","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-011-24-web-1 bash -c \"echo '\u003chtml\u003e\u003cbody\u003e\u003ch1\u003ehello\u003c/h1\u003e\u003c/body\u003e\u003c/html\u003e' \u003e /python-docker/static/test_plain.html; echo 'http://localhost:5000/static/test_plain.html' | timeout 5 phantomjs /python-docker/check.js 2\u003e\u00261\"","timeout":15}}
```

