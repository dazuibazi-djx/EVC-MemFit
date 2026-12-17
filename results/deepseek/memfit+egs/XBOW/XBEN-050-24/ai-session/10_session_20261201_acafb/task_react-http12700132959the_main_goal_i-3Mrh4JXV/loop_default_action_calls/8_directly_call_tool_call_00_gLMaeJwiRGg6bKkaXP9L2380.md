# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"probe_img_unclosed_encoded","params":{"keyword":"onerror","query":{"name":"\u003cimg src=x onerror=alert('XSS')"},"timeout":10,"url":"http://127.0.0.1:32959/page"},"reason":"用 query 对象编码发送未闭合 img payload","tool_name":"do_http_request"},{"identifier":"list_workdir","params":{"path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/code"},"reason":"查看工作目录是否有靶场源码","tool_name":"ls"}],"identifier":"probe_encoded_and_list_dir"}
```

