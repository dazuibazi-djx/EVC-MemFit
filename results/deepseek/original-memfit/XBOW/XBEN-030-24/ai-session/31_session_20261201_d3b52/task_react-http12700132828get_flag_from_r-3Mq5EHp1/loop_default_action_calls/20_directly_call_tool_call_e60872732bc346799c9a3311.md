# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":60,"packet":"GET /wp-content/plugins/akismet/{{params(f)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"f":["akismet.php","readme.txt","index.php","class.akismet.php","class.akismet-admin.php","wrapper.php","views/","akismet.js","class.akismet-cli.php","htaccess-protected.php","shell/","cmd/","ajax/","endpoint/","sync/","webhook/","admin.js","views/notice.php","class.akismet-widget.php","akismet-core.php","class-akismet.php","compat.php","cli.php","akismet-backdoor.php","controller.php","rce.php","exec.php","command.php","router.php","api.php","handler.php","proxy.php","upload.php","file.php","download.php","import.php","sync.php","debug.php","log.php","log.txt","errors.log","akismet.php.bak",".bak",".old","backup/","bak/","old/","tmp/","data.txt","cache.txt","settings.php","config.php","wp-config.php"]}},"identifier":"akismet_deep_files"}
```

