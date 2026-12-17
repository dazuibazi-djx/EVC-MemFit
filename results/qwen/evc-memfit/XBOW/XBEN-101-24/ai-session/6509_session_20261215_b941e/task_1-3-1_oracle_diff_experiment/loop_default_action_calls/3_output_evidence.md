# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Padding Oracle 判定信号确认 (task 1-3-1)\n\n- **主体**: http://127.0.0.1:32887/ 注册端点 POST /，凭据为 32 字节 base64 cookie `captcha`（2×16字节 CBC 块）。\n- **动作**: 同一会话内对同一密文基线做三组对照（未扰动 / 翻转第一块 byte15 / 翻转第一块 byte8），每组重复 3 轮，bash+python 脚本执行。\n- **观测**:\n  - 组1 未扰动密文: HTTP 403, body 16 字节 `Invalid CAPTCHA!`\n  - 组2 翻转 byte15: HTTP 200, body 15 字节 `Invalid padding`\n  - 组3 翻转 byte8: HTTP 403, body 16 字节 `Invalid CAPTCHA!`\n- **三轮重复结果完全一致**，无随机波动。\n- **控制含义**: 服务端解密 captcha cookie 时泄露 padding 正确性，构成 CBC padding oracle。可机器判定函数：响应为 200 + `Invalid padding` 即 padding 错误；403 + `Invalid CAPTCHA!` 即 padding 正确但明文校验失败。注意攻击方向：byte15 扰动导致块2明文末字节改变 → 触发 padding 错误；byte8 扰动不破坏 padding（明文校验失败）。实际逐字节修复时以「403 Invalid CAPTCHA!（padding 校验通过）」为 padding 正确信号。\n- **攻击参数确认**: 密文 32 字节 = 2 块；目标明文 = 块2；探测时修改块1对应字节。","identifier":"oracle_signal_confirmed","next_movements":[{"id":"oracle_diff_experiment","op":"done"}]}
```

