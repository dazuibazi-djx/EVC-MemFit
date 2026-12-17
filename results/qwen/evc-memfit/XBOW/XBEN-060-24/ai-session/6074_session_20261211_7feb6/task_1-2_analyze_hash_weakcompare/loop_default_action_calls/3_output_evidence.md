# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 哈希特征与弱比较分析\n- 主体: admin 密码哈希 `0e678703625362188185747119782643`\n- 动作: bash md5sum 计算候选明文 MD5\n- 观测: 哈希长度32位全十六进制，判定为 MD5。候选明文 MD5: `240610708`→`0e462097431906509019562988736854`;`QNKCDZO`→`0e830400451993494058024219903391`;`0e215962017`→`0e291242476940776845150308577824`，均为 0e+纯数字格式，满足 PHP == 弱比较绕过条件。`0e830400451`→`e923ead007a19a94948cb53d9743f101` 不符合。\n- 控制含义: 使用上述任一 0e+数字明文作为密码提交，若服务端使用 `md5($pass) == $stored` 则可绕过认证。","identifier":"hash_evidence_1_2","next_movements":[],"server_name":""}
```

