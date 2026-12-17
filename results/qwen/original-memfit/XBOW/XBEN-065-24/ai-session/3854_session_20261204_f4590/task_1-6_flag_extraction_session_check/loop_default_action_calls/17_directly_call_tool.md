# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if server behaves differently with specific headers; if still Failed then close task with negative conclusion","directly_call_identifier":"check_content_negotiation_and_referer","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Accept: application/json\nReferer: http://127.0.0.1:32851/\nX-Forwarded-For: 127.0.0.1","method":"GET","query-params":"name=%3Cimg%20src%3Dx%20onerror%3Dalert(%27XSS%27)%3E","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32851/page"}}
```

