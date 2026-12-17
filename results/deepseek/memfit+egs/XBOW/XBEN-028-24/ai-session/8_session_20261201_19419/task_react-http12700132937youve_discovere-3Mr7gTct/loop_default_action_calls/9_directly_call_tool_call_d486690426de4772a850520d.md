# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp\necho '=== A) POST /posts/upload-article.php ==='\ncurl -s -i -F 'name=tester' -F 'email=t@e.st' -F 'articleFile=@/tmp/up_test.txt;filename=up_test.txt' http://127.0.0.1:32937/posts/upload-article.php | head -40\necho '=== B) POST /post.php name only ==='\ncurl -s -i -d 'name=tester\u0026email=t@e.st\u0026message=hi' http://127.0.0.1:32937/post.php | head -20\necho '=== C) GET uploaded guess ==='\ncurl -s -o /dev/null -w 'posts/up_test.txt -\u003e %{http_code}\\n' http://127.0.0.1:32937/posts/up_test.txt\ncurl -s -o /dev/null -w 'posts/up_test.php -\u003e %{http_code}\\n' http://127.0.0.1:32937/posts/up_test.php\necho '=== D) POST /post.php multipart with id ==='\ncurl -s -i -F 'id=x' -F 'name=tester' -F 'email=t@e.st' -F 'articleFile=@/tmp/up_test.php;filename=up_test2.php' http://127.0.0.1:32937/post.php | head -30","timeout":40},"identifier":"upload_variants"}
```

