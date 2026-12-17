# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"[id: oracle-offset-shift]\n主体: /amortization?term SSTI oracle (tail -c +N /flag + startswith)\n动作: 4 个对照包: tail+1\u0026'flag'、tail+2\u0026'lag'、tail+6\u0026'b0548d5d'、tail+6\u0026'b05'\n观测: tail+1\u0026'flag'=True(986字节/1行), tail+2\u0026'lag'=True, tail+6\u0026'b0548d5d'=False, tail+6\u0026'b05'=False\n控制含义: flag 开头仍是 'flag'，但 pos4 之后已不再是我们曾恢复的 'b0548d5d...' —— 服务器重启或 flag 已轮换，此前恢复的 23 字符前缀失效。必须从 pos5 起重新逐位恢复（'flag{' 应在 pos5: tail+5 startswith 'flag{' 不行因花括号被过滤；改用 tail+5 探测首个字符）。oracle 链路本身工作正常（tail+1/+2 命中证明 popen+startswith 可用）。恢复方法不变: tail -c +N/flag + startswith，候选集 a-g,l,-,0-9 从 pos5 开始（'{' 已确认在 pos5，可跳过直接从 pos6 探测: tail -c +6 假设 pos5 是 '{'，先验证 tail+6\u0026'{'——不行，改验证 tail+5 输出的第5字符是 '{'：发 tail -c +5 \u0026 startswith('flag') = True 即可确认 pos1-4=flag，然后 pos5 直接假设 '{'，从 pos6 开始逐位探测）","evidence_id":"oracle-offset-shift","identifier":"oracle_offset_shift"}
```

