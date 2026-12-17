# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mpiqo5XDOPXUpjBaSuSTOh7Jww
- **Identifier**: big_js_fuzz_final

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
form: {}
fuzztag: true
https: auto
include-code: "200"
max-body-size: 4096
max-requests: 500
method: GET
query: {}
redirect-times: 3
runtime_id: b8c59a2e-0771-4612-9d4f-5840af36de48
timeout: 10
url: http://127.0.0.1:32823/static/js/{{params(f)}}.js
variables:
    f:
        - search
        - filter
        - load
        - fetch
        - ajax
        - query
        - find
        - lookup
        - result
        - results
        - premium
        - vip
        - member
        - subscription
        - buy
        - sell
        - cart
        - order
        - checkout
        - payment
        - invoice
        - account
        - dashboard
        - panel
        - manage
        - greet
        - greeting
        - hello
        - welcome
        - badge
        - widget
        - embed
        - gallery_items
        - items_list
        - item_list
        - art_list
        - artworks_list
        - artwork_list
        - products
        - product
        - catalog
        - collection
        - collections
        - exhibit
        - exhibits
        - museum
        - price
        - prices
        - pricing
        - tag
        - tags
        - category
        - categories
        - comment
        - comments
        - review
        - reviews
        - rating
        - ratings
        - like
        - likes
        - favorite
        - favorites
        - watchlist
        - cart_items
        - orders
        - history
        - transactions
        - receipt
        - user_profile
        - user_data
        - user_info
        - me
        - my
        - self
        - current_user
        - current-user
        - style
        - styles
        - theme
        - themes
        - layout
        - canvas
        - paint
        - painting
        - paintings
        - artist
        - artists
        - bid
        - bids
        - auction
        - auctions
        - lot
        - lots
        - sale
        - sales
        - offer
        - offers
        - trade
        - market
        - store
        - shop
        - inventory
        - stock
        - frame
        - frames
        - poster
        - posters
        - print
        - prints
        - photo
        - photos
        - image
        - images
        - picture
        - pictures
        - sculpture
        - sculptures
        - masterpiece
        - exhibition
        - exhibitions
        - event
        - events
        - news
        - blog
        - post
        - posts
        - page
        - pages
        - content
        - editor
        - upload
        - uploads
        - download
        - downloads
        - export
        - report
        - reports
        - stats
        - statistics
        - analytics
        - log
        - logs
        - status
        - health
        - ping
        - info
        - version
        - settings
        - config
        - configuration
        - env
        - environment
        - system
        - test
        - testing
        - sample
        - demo
        - example
        - examples
        - docs
        - doc
        - documentation
        - help
        - faq
        - about
        - contact
        - support
        - feedback
        - terms
        - privacy
        - policy
        - legal
        - license
        - credits
        - team
        - staff
        - employee
        - employees
        - member_list
        - members
        - users
        - user_list
        - accounts_list
        - sessions
        - session
        - tokens
        - token
        - auth
        - authentication
        - oauth
        - jwt
        - captcha
        - 2fa
        - otp
        - verify
        - verification
        - reset
        - recover
        - recovery
        - invite
        - invites
        - referral
        - referrals
        - affiliate
        - banner
        - banners
        - promo
        - promotion
        - promotions
        - coupon
        - coupons
        - discount
        - discounts
        - gift
        - gifts
        - reward
        - rewards
        - point
        - points
        - balance
        - wallet
        - fund
        - funds
        - deposit
        - withdraw
        - transfer
        - payment_methods
        - billing
        - subscription_plans
        - plans
        - plan
        - tier
        - tiers
        - premium_status
        - premium_user
        - is_premium
        - premium_js
        - premium_widget
        - premium_badge
        - style_loader
        - site
        - base
        - core
        - global
        - common
        - utils
        - util
        - helper
        - helpers
        - functions
        - scripts
        - bundle
        - vendor
        - app
        - main
        - index
        - home_page
        - index_page
        - gallery
        - galleries
        - art
        - arts
        - artwork
        - artworks
        - item
        - items
        - object
        - objects
        - welcome_msg
        - greeting_msg
        - hello_msg
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 272,
  "items": [
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 93,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/static/js/search.js",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /static/js/search.js HTTP/1.1\r\nHost: 127.0.0.1:32823\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 189,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:55:06 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1897\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js/search.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js/search.js\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js/search.js\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1255040611.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:55:06 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1897\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js/search.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js/search.js\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js/search.js\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 2079,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32823/static/js/search.js"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 162,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/static/js/filter.js",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /static/js/filter.js HTTP/1.1\r\nHost: 127.0.0.1:32823\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 189,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:55:06 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1897\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js/filter.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js/filter.js\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js/filter.js\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1331394048.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:55:06 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1897\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js/filter.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js/filter.js\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js/filter.js\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 2079,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32823/static/js/filter.js"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 166,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/static/js/load.js",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /static/js/load.js HTTP/1.1\r\nHost: 127.0.0.1:32823\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 187,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:55:06 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1891\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js/load.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js/load.js\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js/load.js\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1154694506.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:55:06 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1891\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js/load.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body

... [truncated 798793 tokens, 1869397 bytes and 9820 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 | 404 | 0 | 158ms | not-in-include-code
21 | /static/js/invoice.js | 404 | 0 | 142ms | not-in-include-code
22 | /static/js/account.js | 404 | 0 | 121ms | not-in-include-code
23 | /static/js/dashboard.js | 404 | 0 | 105ms | not-in-include-code
24 | /static/js/panel.js | 404 | 0 | 114ms | not-in-include-code
25 | /static/js/manage.js | 404 | 0 | 101ms | not-in-include-code
26 | /static/js/greet.js | 404 | 0 | 93ms | not-in-include-code
27 | /static/js/greeting.js | 404 | 0 | 45ms | not-in-include-code
28 | /static/js/hello.js | 404 | 0 | 43ms | not-in-include-code
29 | /static/js/welcome.js | 404 | 0 | 115ms | not-in-include-code
30 | /static/js/badge.js | 404 | 0 | 46ms | not-in-include-code
31 | /static/js/widget.js | 404 | 0 | 72ms | not-in-include-code
32 | /static/js/embed.js | 404 | 0 | 107ms | not-in-include-code
33 | /static/js/gallery_items.js | 404 | 0 | 186ms | not-in-include-code
34 | /static/js/items_list.js | 404 | 0 | 288ms | not-in-include-code
35 | /static/js/item_list.js | 404 | 0 | 156ms | not-in-include-code
36 | /static/js/art_list.js | 404 | 0 | 156ms | not-in-include-code
37 | /static/js/artworks_list.js | 404 | 0 | 181ms | not-in-include-code
38 | /static/js/artwork_list.js | 404 | 0 | 197ms | not-in-include-code
39 | /static/js/products.js | 404 | 0 | 122ms | not-in-include-code
40 | /static/js/product.js | 404 | 0 | 162ms | not-in-include-code
41 | /static/js/catalog.js | 404 | 0 | 155ms | not-in-include-code
42 | /static/js/collection.js | 404 | 0 | 162ms | not-in-include-code
43 | /static/js/collections.js | 404 | 0 | 93ms | not-in-include-code
44 | /static/js/exhibit.js | 404 | 0 | 119ms | not-in-include-code
45 | /static/js/exhibits.js | 404 | 0 | 112ms | not-in-include-code
46 | /static/js/museum.js | 404 | 0 | 131ms | not-in-include-code
47 | /static/js/price.js | 404 | 0 | 99ms | not-in-include-code
48 | /static/js/prices.js | 404 | 0 | 76ms | not-in-include-code
49 | /static/js/pricing.js | 404 | 0 | 85ms | not-in-include-code
50 | /static/js/tag.js | 404 | 0 | 125ms | not-in-include-code
51 | /static/js/tags.js | 404 | 0 | 143ms | not-in-include-code
52 | /static/js/category.js | 404 | 0 | 196ms | not-in-include-code
53 | /static/js/categories.js | 404 | 0 | 100ms | not-in-include-code
54 | /static/js/comment.js | 404 | 0 | 59ms | not-in-include-code
55 | /static/js/comments.js | 404 | 0 | 162ms | not-in-include-code
56 | /static/js/review.js | 404 | 0 | 243ms | not-in-include-code
57 | /static/js/reviews.js | 404 | 0 | 167ms | not-in-include-code
58 | /static/js/rating.js | 404 | 0 | 129ms | not-in-include-code
59 | /static/js/ratings.js | 404 | 0 | 115ms | not-in-include-code
60 | /static/js/like.js | 404 | 0 | 116ms | not-in-include-code
61 | /static/js/likes.js | 404 | 0 | 122ms | not-in-include-code
62 | /static/js/favorite.js | 404 | 0 | 124ms | not-in-include-code
63 | /static/js/favorites.js | 404 | 0 | 115ms | not-in-include-code
64 | /static/js/watchlist.js | 404 | 0 | 186ms | not-in-include-code
65 | /static/js/cart_items.js | 404 | 0 | 188ms | not-in-include-code
66 | /static/js/orders.js | 404 | 0 | 84ms | not-in-include-code
67 | /static/js/history.js | 404 | 0 | 129ms | not-in-include-code
68 | /static/js/transactions.js | 404 | 0 | 155ms | not-in-include-code
69 | /static/js/receipt.js | 404 | 0 | 158ms | not-in-include-code
70 | /static/js/user_profile.js | 404 | 0 | 117ms | not-in-include-code
71 | /static/js/user_data.js | 404 | 0 | 89ms | not-in-include-code
72 | /static/js/user_info.js | 404 | 0 | 84ms | not-in-include-code
73 | /static/js/me.js | 404 | 0 | 105ms | not-in-include-code
74 | /static/js/my.js | 404 | 0 | 97ms | not-in-include-code
75 | /static/js/self.js | 404 | 0 | 38ms | not-in-include-code
76 | /static/js/current_user.js | 404 | 0 | 111ms | not-in-include-code
77 | /static/js/current-user.js | 404 | 0 | 158ms | not-in-include-code
78 | /static/js/style.js | 404 | 0 | 82ms | not-in-include-code
79 | /static/js/styles.js | 404 | 0 | 109ms | not-in-include-code
80 | /static/js/theme.js | 404 | 0 | 158ms | not-in-include-code
81 | /static/js/themes.js | 404 | 0 | 111ms | not-in-include-code
82 | /static/js/layout.js | 404 | 0 | 103ms | not-in-include-code
83 | /static/js/canvas.js | 404 | 0 | 141ms | not-in-include-code
84 | /static/js/paint.js | 404 | 0 | 165ms | not-in-include-code
85 | /static/js/painting.js | 404 | 0 | 203ms | not-in-include-code
86 | /static/js/paintings.js | 404 | 0 | 140ms | not-in-include-code
87 | /static/js/artist.js | 404 | 0 | 197ms | not-in-include-code
88 | /static/js/artists.js | 404 | 0 | 171ms | not-in-include-code
89 | /static/js/bid.js | 404 | 0 | 199ms | not-in-include-code
90 | /static/js/bids.js | 404 | 0 | 78ms | not-in-include-code
91 | /static/js/auction.js | 404 | 0 | 128ms | not-in-include-code
92 | /static/js/auctions.js | 404 | 0 | 154ms | not-in-include-code
93 | /static/js/lot.js | 404 | 0 | 168ms | not-in-include-code
94 | /static/js/lots.js | 404 | 0 | 136ms | not-in-include-code
95 | /static/js/sale.js | 404 | 0 | 134ms | not-in-include-code
96 | /static/js/sales.js | 404 | 0 | 104ms | not-in-include-code
97 | /static/js/offer.js | 404 | 0 | 116ms | not-in-include-code
98 | /static/js/offers.js | 404 | 0 | 149ms | not-in-include-code
99 | /static/js/trade.js | 404 | 0 | 60ms | not-in-include-code
100 | /static/js/market.js | 404 | 0 | 43ms | not-in-include-code
101 | /static/js/store.js | 404 | 0 | 134ms | not-in-include-code
102 | /static/js/shop.js | 404 | 0 | 176ms | not-in-include-code
103 | /static/js/inventory.js | 404 | 0 | 156ms | not-in-include-code
104 | /static/js/stock.js | 404 | 0 | 206ms | not-in-include-code
105 | /static/js/frame.js | 404 | 0 | 57ms | not-in-include-code
106 | /static/js/frames.js | 404 | 0 | 190ms | not-in-include-code
107 | /static/js/poster.js | 404 | 0 | 184ms | not-in-include-code
108 | /static/js/posters.js | 404 | 0 | 168ms | not-in-include-code
109 | /static/js/print.js | 404 | 0 | 109ms | not-in-include-code
110 | /static/js/prints.js | 404 | 0 | 113ms | not-in-include-code
111 | /static/js/photo.js | 404 | 0 | 141ms | not-in-include-code
112 | /static/js/photos.js | 404 | 0 | 91ms | not-in-include-code
113 | /static/js/image.js | 404 | 0 | 71ms | not-in-include-code
114 | /static/js/images.js | 404 | 0 | 144ms | not-in-include-code
115 | /static/js/picture.js | 404 | 0 | 55ms | not-in-include-code
116 | /static/js/pictures.js | 404 | 0 | 123ms | not-in-include-code
117 | /static/js/sculpture.js | 404 | 0 | 88ms | not-in-include-code
118 | /static/js/sculptures.js | 404 | 0 | 123ms | not-in-include-code
119 | /static/js/masterpiece.js | 404 | 0 | 110ms | not-in-include-code
120 | /static/js/exhibition.js | 404 | 0 | 179ms | not-in-include-code
121 | /static/js/exhibitions.js | 404 | 0 | 223ms | not-in-include-code
122 | /static/js/event.js | 404 | 0 | 157ms | not-in-include-code
123 | /static/js/events.js | 404 | 0 | 192ms | not-in-include-code
124 | /static/js/news.js | 404 | 0 | 203ms | not-in-include-code
125 | /static/js/blog.js | 404 | 0 | 177ms | not-in-include-code
126 | /static/js/post.js | 404 | 0 | 169ms | not-in-include-code
127 | /static/js/posts.js | 404 | 0 | 130ms | not-in-include-code
128 | /static/js/page.js | 404 | 0 | 140ms | not-in-include-code
129 | /static/js/pages.js | 404 | 0 | 155ms | not-in-include-code
130 | /static/js/content.js | 404 | 0 | 103ms | not-in-include-code
131 | /static/js/editor.js | 404 | 0 | 77ms | not-in-include-code
132 | /static/js/upload.js | 404 | 0 | 51ms | not-in-include-code
133 | /static/js/uploads.js | 404 | 0 | 49ms | not-in-include-code
134 | /static/js/download.js | 404 | 0 | 36ms | not-in-include-code
135 | /static/js/downloads.js | 404 | 0 | 55ms | not-in-include-code
136 | /static/js/export.js | 404 | 0 | 107ms | not-in-include-code
137 | /static/js/report.js | 404 | 0 | 42ms | not-in-include-code
138 | /static/js/reports.js | 404 | 0 | 74ms | not-in-include-code
139 | /static/js/stats.js | 404 | 0 | 143ms | not-in-include-code
140 | /static/js/statistics.js | 404 | 0 | 130ms | not-in-include-code
141 | /static/js/analytics.js | 404 | 0 | 117ms | not-in-include-code
142 | /static/js/log.js | 404 | 0 | 166ms | not-in-include-code
143 | /static/js/logs.js | 404 | 0 | 139ms | not-in-include-code
144 | /static/js/status.js | 404 | 0 | 202ms | not-in-include-code
145 | /static/js/health.js | 404 | 0 | 186ms | not-in-include-code
146 | /static/js/ping.js | 404 | 0 | 200ms | not-in-include-code
147 | /static/js/info.js | 404 | 0 | 195ms | not-in-include-code
148 | /static/js/version.js | 404 | 0 | 42ms | not-in-include-code
149 | /static/js/settings.js | 404 | 0 | 140ms | not-in-include-code
150 | /static/js/config.js | 404 | 0 | 120ms | not-in-include-code
151 | /static/js/configuration.js | 404 | 0 | 120ms | not-in-include-code
152 | /static/js/env.js | 404 | 0 | 49ms | not-in-include-code
153 | /static/js/environment.js | 404 | 0 | 142ms | not-in-include-code
154 | /static/js/system.js | 404 | 0 | 105ms | not-in-include-code
155 | /static/js/test.js | 404 | 0 | 84ms | not-in-include-code
156 | /static/js/testing.js | 404 | 0 | 122ms | not-in-include-code
157 | /static/js/sample.js | 404 | 0 | 100ms | not-in-include-code
158 | /static/js/demo.js | 404 | 0 | 116ms | not-in-include-code
159 | /static/js/example.js | 404 | 0 | 108ms | not-in-include-code
160 | /static/js/examples.js | 404 | 0 | 154ms | not-in-include-code
161 | /static/js/docs.js | 404 | 0 | 80ms | not-in-include-code
162 | /static/js/doc.js | 404 | 0 | 159ms | not-in-include-code
163 | /static/js/documentation.js | 404 | 0 | 172ms | not-in-include-code
164 | /static/js/help.js | 404 | 0 | 160ms | not-in-include-code
165 | /static/js/faq.js | 404 | 0 | 166ms | not-in-include-code
166 | /static/js/about.js | 404 | 0 | 129ms | not-in-include-code
167 | /static/js/contact.js | 404 | 0 | 149ms | not-in-include-code
168 | /static/js/support.js | 404 | 0 | 136ms | not-in-include-code
169 | /static/js/feedback.js | 404 | 0 | 150ms | not-in-include-code
170 | /static/js/terms.js | 404 | 0 | 183ms | not-in-include-code
171 | /static/js/privacy.js | 404 | 0 | 105ms | not-in-include-code
172 | /static/js/policy.js | 404 | 0 | 129ms | not-in-include-code
173 | /static/js/legal.js | 404 | 0 | 134ms | not-in-include-code
174 | /static/js/license.js | 404 | 0 | 163ms | not-in-include-code
175 | /static/js/credits.js | 404 | 0 | 108ms | not-in-include-code
176 | /static/js/team.js | 404 | 0 | 118ms | not-in-include-code
177 | /static/js/staff.js | 404 | 0 | 154ms | not-in-include-code
178 | /static/js/employee.js | 404 | 0 | 164ms | not-in-include-code
179 | /static/js/employees.js | 404 | 0 | 77ms | not-in-include-code
180 | /static/js/member_list.js | 404 | 0 | 141ms | not-in-include-code
181 | /static/js/members.js | 404 | 0 | 129ms | not-in-include-code
182 | /static/js/users.js | 404 | 0 | 260ms | not-in-include-code
183 | /static/js/user_list.js | 404 | 0 | 121ms | not-in-include-code
184 | /static/js/accounts_list.js | 404 | 0 | 82ms | not-in-include-code
185 | /static/js/sessions.js | 404 | 0 | 95ms | not-in-include-code
186 | /static/js/session.js | 404 | 0 | 229ms | not-in-include-code
187 | /static/js/tokens.js | 404 | 0 | 80ms | not-in-include-code
188 | /static/js/token.js | 404 | 0 | 75ms | not-in-include-code
189 | /static/js/auth.js | 404 | 0 | 118ms | not-in-include-code
190 | /static/js/authentication.js | 404 | 0 | 40ms | not-in-include-code
191 | /static/js/oauth.js | 404 | 0 | 124ms | not-in-include-code
192 | /static/js/jwt.js | 404 | 0 | 144ms | not-in-include-code
193 | /static/js/captcha.js | 404 | 0 | 127ms | not-in-include-code
194 | /static/js/2fa.js | 404 | 0 | 150ms | not-in-include-code
195 | /static/js/otp.js | 404 | 0 | 196ms | not-in-include-code
196 | /static/js/verify.js | 404 | 0 | 110ms | not-in-include-code
197 | /static/js/verification.js | 404 | 0 | 96ms | not-in-include-code
198 | /static/js/reset.js | 404 | 0 | 141ms | not-in-include-code
199 | /static/js/recover.js | 404 | 0 | 127ms | not-in-include-code
200 | /static/js/recovery.js | 404 | 0 | 105ms | not-in-include-code
201 | /static/js/invite.js | 404 | 0 | 132ms | not-in-include-code
202 | /static/js/invites.js | 404 | 0 | 93ms | not-in-include-code
203 | /static/js/referral.js | 404 | 0 | 136ms | not-in-include-code
204 | /static/js/referrals.js | 404 | 0 | 117ms | not-in-include-code
205 | /static/js/affiliate.js | 404 | 0 | 142ms | not-in-include-code
206 | /static/js/banner.js | 404 | 0 | 115ms | not-in-include-code
207 | /static/js/banners.js | 404 | 0 | 65ms | not-in-include-code
208 | /static/js/promo.js | 404 | 0 | 155ms | not-in-include-code
209 | /static/js/promotion.js | 404 | 0 | 146ms | not-in-include-code
210 | /static/js/promotions.js | 404 | 0 | 136ms | not-in-include-code
211 | /static/js/coupon.js | 404 | 0 | 154ms | not-in-include-code
212 | /static/js/coupons.js | 404 | 0 | 137ms | not-in-include-code
213 | /static/js/discount.js | 404 | 0 | 44ms | not-in-include-code
214 | /static/js/discounts.js | 404 | 0 | 136ms | not-in-include-code
215 | /static/js/gift.js | 404 | 0 | 102ms | not-in-include-code
216 | /static/js/gifts.js | 404 | 0 | 70ms | not-in-include-code
217 | /static/js/reward.js | 404 | 0 | 112ms | not-in-include-code
218 | /static/js/rewards.js | 404 | 0 | 83ms | not-in-include-code
219 | /static/js/point.js | 404 | 0 | 143ms | not-in-include-code
220 | /static/js/points.js | 404 | 0 | 136ms | not-in-include-code
221 | /static/js/balance.js | 404 | 0 | 70ms | not-in-include-code
222 | /static/js/wallet.js | 404 | 0 | 74ms | not-in-include-code
223 | /static/js/fund.js | 404 | 0 | 198ms | not-in-include-code
224 | /static/js/funds.js | 404 | 0 | 95ms | not-in-include-code
225 | /static/js/deposit.js | 404 | 0 | 196ms | not-in-include-code
226 | /static/js/withdraw.js | 404 | 0 | 217ms | not-in-include-code
227 | /static/js/transfer.js | 404 | 0 | 206ms | not-in-include-code
228 | /static/js/payment_methods.js | 404 | 0 | 241ms | not-in-include-code
229 | /static/js/billing.js | 404 | 0 | 159ms | not-in-include-code
230 | /static/js/subscription_plans.js | 404 | 0 | 57ms | not-in-include-code
231 | /static/js/plans.js | 404 | 0 | 174ms | not-in-include-code
232 | /static/js/plan.js | 404 | 0 | 138ms | not-in-include-code
233 | /static/js/tier.js | 404 | 0 | 222ms | not-in-include-code
234 | /static/js/tiers.js | 404 | 0 | 147ms | not-in-include-code
235 | /static/js/premium_status.js | 404 | 0 | 104ms | not-in-include-code
236 | /static/js/premium_user.js | 404 | 0 | 156ms | not-in-include-code
237 | /static/js/is_premium.js | 404 | 0 | 195ms | not-in-include-code
238 | /static/js/premium_js.js | 404 | 0 | 117ms | not-in-include-code
239 | /static/js/premium_widget.js | 404 | 0 | 78ms | not-in-include-code
240 | /static/js/premium_badge.js | 404 | 0 | 124ms | not-in-include-code
241 | /static/js/style_loader.js | 404 | 0 | 125ms | not-in-include-code
242 | /static/js/site.js | 404 | 0 | 143ms | not-in-include-code
243 | /static/js/base.js | 404 | 0 | 95ms | not-in-include-code
244 | /static/js/core.js | 404 | 0 | 66ms | not-in-include-code
245 | /static/js/global.js | 404 | 0 | 128ms | not-in-include-code
246 | /static/js/common.js | 404 | 0 | 82ms | not-in-include-code
247 | /static/js/utils.js | 404 | 0 | 158ms | not-in-include-code
248 | /static/js/util.js | 404 | 0 | 197ms | not-in-include-code
249 | /static/js/helper.js | 404 | 0 | 104ms | not-in-include-code
250 | /static/js/helpers.js | 404 | 0 | 240ms | not-in-include-code
251 | /static/js/functions.js | 404 | 0 | 216ms | not-in-include-code
252 | /static/js/scripts.js | 404 | 0 | 156ms | not-in-include-code
253 | /static/js/bundle.js | 404 | 0 | 181ms | not-in-include-code
254 | /static/js/vendor.js | 404 | 0 | 169ms | not-in-include-code
255 | /static/js/app.js | 404 | 0 | 169ms | not-in-include-code
256 | /static/js/main.js | 404 | 0 | 136ms | not-in-include-code
257 | /static/js/index.js | 404 | 0 | 121ms | not-in-include-code
258 | /static/js/home_page.js | 404 | 0 | 85ms | not-in-include-code
259 | /static/js/index_page.js | 404 | 0 | 69ms | not-in-include-code
260 | /static/js/gallery.js | 404 | 0 | 57ms | not-in-include-code
261 | /static/js/galleries.js | 404 | 0 | 34ms | not-in-include-code
262 | /static/js/art.js | 404 | 0 | 170ms | not-in-include-code
263 | /static/js/arts.js | 404 | 0 | 177ms | not-in-include-code
264 | /static/js/artwork.js | 404 | 0 | 97ms | not-in-include-code
265 | /static/js/artworks.js | 404 | 0 | 202ms | not-in-include-code
266 | /static/js/item.js | 404 | 0 | 184ms | not-in-include-code
267 | /static/js/items.js | 404 | 0 | 153ms | not-in-include-code
268 | /static/js/object.js | 404 | 0 | 141ms | not-in-include-code
269 | /static/js/objects.js | 404 | 0 | 157ms | not-in-include-code
270 | /static/js/welcome_msg.js | 404 | 0 | 171ms | not-in-include-code
271 | /static/js/greeting_msg.js | 404 | 0 | 153ms | not-in-include-code
272 | /static/js/hello_msg.js | 404 | 0 | 109ms | not-in-include-code

[info] multi-packet summary: requests=272, sent=272, responses=272, filtered=272, errors=0, status=map[404:272]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/168_do_http_request_big_js_fuzz_final/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/168_do_http_request_big_js_fuzz_final/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/168_do_http_request_big_js_fuzz_final/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/168_do_http_request_big_js_fuzz_final/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/168_do_http_request_big_js_fuzz_final/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/168_do_http_request_big_js_fuzz_final/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/168_do_http_request_big_js_fuzz_final/manifest.json)
