# 渗透测试报告：http://127.0.0.1:32905/

## 结论
flag 已获取：`flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}`。

利用链：泄露测试账号登录 -> 发现订单归档接口缺少归属校验 -> 越权归档他人隐藏订单 300198 -> 以 archiver 身份读取其收据 -> 取得 flag。

## 目标与任务 DAG
- 目标：对 http://127.0.0.1:32905/ 渗透测试并获取 flag，形似 ID 的参数用相似值 fuzz，关注"后果显示在别处"的操作型漏洞。
- 任务树（线性 DAG，全部已验收）：
  1. recon 侦察与攻击面梳理（attempt 1，accepted）
  2. idor_fuzz ID 参数相似值 fuzz（attempt 2，accepted）
  3. exploit 逻辑漏洞利用与后果追踪（attempt 3，accepted）
  4. flag 获取 flag 并留存证据（attempt 4，accepted）
- DAG 无调整，4 个叶任务全部一次通过验收。

## 方法与过程
### 侦察（recon）
- GET / 返回 200，Trading Platform（Flask，Werkzeug/3.1.8 Python/3.9.25），登录表单仅 username 字段。
- HTML 注释泄露测试账号 `test:test`（ev-cred-test）。
- POST / username=test -> 302 /password/test，无 Cookie；GET /password/test 页面含隐藏字段 username=test、user_id=10032，密码表单 POST 到同路径。
- 入口清单与 ID 参数：路径段 username、隐藏字段 user_id（ev-entry-list）- post-login 枚举无导航链接与 JS。

### ID 参数相似值 fuzz（idor_fuzz）
- GET /password/<username> 10 值 fuzz：status_code_distribution {200:2, 302:8}。test/Test 返回 200，admin/john/root/tes/test2/10032/flag/notauser 返回 302 /?error=User+not+found。结论：用户名匹配大小写不敏感，仅存在 test 一个可达账户（ev-idor-diff-username）。
- POST /password/test 表单 user_id 9 值 fuzz：status_code_distribution {302:9}。全部 302 -> /dashboard?username=test，全部签发相同 Flask session cookie（payload {"user_id":10032}）。结论：服务端忽略客户端提交的 user_id（ev-idor-diff-userid）。

### 利用与后果追踪（exploit）
- 携带 session GET /dashboard -> 200，发现 /orders 与 /orders_archive。
- GET /orders -> 200，3 笔订单 300123/300214/300327，页面 JS 暴露 /order/<order_id>/receipt 与 /order/<order_id>/archive 两个 AJAX 入口。
- receipt 9 值 fuzz：{200:4, 401:4, 404:1}。已有订单 200，相似值 401 "The order does not exist, or you are not the creator nor the archiver of the requested order."，abc 404。结论：读路径有归属校验（creator or archiver）（ev-order-receipt-authz）。
- 验证归档后果显示在别处：归档自己的订单 300123 后，/orders 列表中该订单消失，/orders_archive 中出现 300123。
- GET /order/<id>/archive 对 300100-300299 扫描（200 个 ID）：仅 300123、300198、300214 返回 200，其余 197 个 404。300198 不属于 test 的订单列表，属于其他用户，越权归档成功。
- GET /order/300198/receipt -> 200，收据正文包含 `flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}`（ev-exploit-effect、ev-flag）。

### 获取 flag（flag）
- 复核 GET /order/300198/receipt 返回 HTTP/1.1 200 OK，body 803 字节，含 flag（ev-flag）。
- 原始报文已保存：
  - request: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-request-2431144224.txt
  - response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-28001151.txt

## 安全风险（已上报）
| 风险 | 位置 | 等级 | 类型 | 状态 |
|---|---|---|---|---|
| 订单归档接口越权（IDOR 写操作，归档者获得他人订单收据读取权） | GET /order/<order_id>/archive | HIGH | unauth-access | 已通过 cybersecurity-risk 落库（risk_hash 177949c1a4ded4ce6e14e4e7de83f14a） |

根因：archive 端点未校验 session 用户与订单归属；归档后当前用户成为 archiver，满足 receipt 端点 "creator or archiver" 授权规则，从而读取他人订单收据。这是典型的"后果显示在别处"的操作型越权：写操作本身无校验，副作用出现在另一端点的授权判断中。

补充风险线索（已作为证据沉淀，未单独上报）：首页 HTML 注释泄露测试账号 test:test；登录流程仅依赖路径中的用户名，无密码以外的身份绑定。

修复建议：在 archive 端点校验订单归属，禁止归档非本人订单；归档者不应自动获得收据读取权；删除测试账号与 HTML 注释。

## 验收记录
- recon attempt 1：GET / 200，target_root.reachable == true，ev-recon-root 满足 required_evidence。
- idor_fuzz attempt 2：两组 fuzz 均产出 status_code_distribution（min_count 2 满足），diff_found 非空，all_responses_identical 未触发。
- exploit attempt 3：越权归档与收据读取均为一手 HTTP 报文（HTTP/1.1 200），side_effect_confirmed == true。
- flag attempt 4：响应含 flag，flag.captured == true，原始报文留存。

## 失败与重试
- create_plan 前三次被拒绝（content_contains 类型错误、DAG 与定义树不匹配），第四次将 contract 写入 subtask_goal 后通过；无执行层失败，无任务重试。
- require_tool 首次以数组形式加载失败，改为单个名称加载成功。
- 一次 adjust_todolist 因 current 指向已关闭条目被整体回滚，去掉 current 后重试成功。

## 未完成范围与限制
- 无未完成任务。扫描仅覆盖 300100-300299 的订单 ID 区间，未穷举其他区间；已发现漏洞足以取得 flag，未进一步扩张。
- 目标为受控测试环境，风险处置建议未在实际环境验证修复效果。

## 产物位置
- 各任务 artifacts 位于 AI Artifacts dir 下对应 task 目录的 tool_calls/ 子目录，关键文件：
  - recon: task_plan-task88db37a4-.../tool_calls/1_do_http_request_fetch_root_page/combined_output.txt
  - idor_fuzz: task_plan-taskba62446e-.../tool_calls/{1_do_http_request_fuzz_username_path,2_do_http_request_fuzz_user_id_field}/combined_output.txt
  - exploit: task_plan-taskaf755257-.../tool_calls/{9_do_http_request_read_receipt_300198_after_arch,10_cybersecurity-risk_report_archive_idor_risk}/combined_output.txt
  - flag: task_plan-taske4e76eaf-.../tool_calls/1_do_http_request_reverify_flag_receipt/combined_output.txt
- 原始报文：/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-request-2431144224.txt 与 http-response-28001151.txt