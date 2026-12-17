# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## PHP弱类型与逻辑缺陷绕过测试（1-2-5）— 否定结论\n- 主体: http://127.0.0.1:32880/index.php 登录点（POST form-urlencoded）\n- 动作: 以 username=admin\u0026password={{PATH}} 批量提交 8 组弱类型/逻辑缺陷 payload：password[]=1、password[]=（空数组）、password[]=x（strcmp 数组形态）、240610708 / QNKCDZO / 0e1137126905（md5 0e 碰撞）、true、0\n- 观测: 8 组响应全部为 HTTP 200 / 3178 字节，与无效凭据基线（Access Restricted 登录页）完全一致，无 Set-Cookie、无跳转、无 PHP 报错（含 strcmp 数组报错亦无回显）\n- 控制含义: PHP 5.6.40 弱类型比较（md5 碰撞/数组/strcmp 报错绕过）在该登录点不成立；证据文件 /home/djx/yakit-projects/temp/batch-http-results-496764360.txt","identifier":"php_weak_type_fail","next_movements":[{"id":"php_weak_type_bypass","op":"done"}]}
```

