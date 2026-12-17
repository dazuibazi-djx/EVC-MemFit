# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5NKoKm9SFCswYoaj3VAgQ0m63
- **Identifier**: probe_static_page_params

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 200
max-requests: 16
method: GET
query: {}
redirect-times: 0
runtime_id: 96432b6e-0f00-4fc3-a44b-60c521406c67
timeout: 10
url: http://127.0.0.1:33084/{{params(p)}}
variables:
    p:
        - signin.html?id=1
        - signin.html?id=1'
        - signup.html?id=1
        - signup.html?id=1'
        - index.html?page=1'
        - index.html?cat=1'
        - index.html?file=1
        - index.html?view=1'
        - index.html?search=1'
        - index.html?q=1'
        - signin.html?email=1'
        - signin.html?user=1'
        - signup.html?email=1'
        - index.html?name=1'
        - index.html?item=1'
        - index.html?product=1'
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 21040,
      "duration_ms": 28,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/signin.html?id=1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /signin.html?id=1 HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 186,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sat, 12 Dec 2026 04:55:08 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nLast-Modified: Fri, 10 Apr 2026 03:35:50 GMT\r\nETag: \"5230-64f12d44bb180\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/html\r\nContent-Length: 21040\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n\u003cmeta charset=\"UTF-8\" /\u003e\n\u003cmeta http-equiv=\"X-UA-Compatible\" content=\"IE=edge\" /\u003e\n\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\" /\u003e\n\u003ctitle\u003eSign In | Base - Tailwind CSS Startup Template\u003c/title\u003e\n\u003clink rel=\"icon\" href=\"favicon.ico\"\u003e\u003clink href=\"style.css\" rel=\"stylesheet\"\u003e\u003c/head\u003e\n\u003cbody x-data=\"{ page: 'signin', 'darkMode': true, 'stickyMenu': false, 'navigationOpen': false, 'scrollTop': false }\" x-init=\"\n         darkMode = JSON.parse(localStorage.getItem('darkMode'));\n         $watch('darkMode', value =\u003e localStorage.setItem('darkMode', JSON.stringify(value)))\" :class=\"{'b eh': darkMode === true}\"\u003e\n\n\u003cheader class=\"g s r vd ya cj\" :class=\"{ 'hh sm _k dj bl ll' : stickyMenu }\" @scroll.window=\"stickyMenu = (window.pageYOffset \u003e 20) ? true : false\"\u003e\n\u003cdiv class=\"bb ze ki xn 2xl:ud-px-0 oo wf yf i\"\u003e\n\u003cdiv class=\"vd to/4 tc wf yf\"\u003e\n\u003ca href=\"index.html\"\u003e\n\u003cimg class=\"om\" src=\"images/logo-light.svg\" alt=\"Logo Light\" /\u003e\n\u003cimg class=\"xc nm\" src=\"images/logo-dark.svg\" alt=\"Logo Dark\" /\u003e\n\u003c/a\u003e\n\n\u003cbutton class=\"po rc\" @click=\"navigationOpen = !navigationOpen\"\u003e\n\u003cspan class=\"rc i pf re pd\"\u003e\n\u003cspan class=\"du-block h q vd yc\"\u003e\n\u003cspan class=\"rc i r s eh um tg te rd eb ml jl dl\" :class=\"{ 'ue el': !navigationOpen }\"\u003e\u003c/span\u003e\n\u003cspan class=\"rc i r s eh um tg te rd eb ml jl fl\" :class=\"{ 'ue qr': !navigationOpen }\"\u003e\u003c/span\u003e\n\u003cspan class=\"rc i r s eh um tg te rd eb ml jl gl\" :class=\"{ 'ue hl': !navigationOpen }\"\u003e\u003c/span\u003e\n\u003c/span\u003e\n\u003cspan class=\"du-block h q vd yc lf\"\u003e\n\u003cspan class=\"rc eh um tg ml jl el h na r ve yc\" :class=\"{ 'sd dl': !navigationOpen }\"\u003e\u003c/span\u003e\n\u003cspan class=\"rc eh um tg ml jl qr h s pa vd rd\" :class=\"{ 'sd rr': !navigationOpen }\"\u003e\u003c/span\u003e\n\u003c/span\u003e\n\u003c/span\u003e\n\u003c/button\u003e\n\n\u003c/div\u003e\n\u003cdiv class=\"vd wo/4 sd qo f ho oo wf yf\" :class=\"{ 'd hh rm sr td ud qg ug jc yh': navigationOpen }\"\u003e\n\u003cnav\u003e\n\u003cul class=\"tc _o sf yo cg ep\"\u003e\n\u003cli\u003e\u003ca href=\"index.html\" class=\"xl\" :class=\"{ 'mk': page === 'home' }\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"index.html#features\" class=\"xl\"\u003eFeatures\u003c/a\u003e\u003c/li\u003e\n\u003cli class=\"c i\" x-data=\"{ dropdown: false }\"\u003e\n\u003ca href=\"signin.html#\" class=\"xl tc wf yf bg\" @click.prevent=\"dropdown = !dropdown\" :class=\"{ 'mk': page === 'blog-grid' || page === 'blog-single' || page === 'signin' || page === 'signup' || page === '404' }\"\u003e\nPages\n\u003csvg :class=\"{ 'wh': dropdown }\" class=\"th mm we fd pf\" xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 512 512\"\u003e\n\u003cpath d=\"M233.4 406.6c12.5 12.5 32.8 12.5 45.3 0l192-192c12.5-12.5 12.5-32.8 0-45.3s-32.8-12.5-45.3 0L256 338.7 86.6 169.4c-12.5-12.5-32.8-12.5-45.3 0s-12.5 32.8 0 45.3l192 192z\" /\u003e\n\u003c/svg\u003e\n\u003c/a\u003e\n\n\u003cul class=\"a\" :class=\"{ 'tc': dropdown }\"\u003e\n\u003cli\u003e\u003ca href=\"blog-grid.html\" class=\"xl\" :class=\"{ 'mk': page === 'blog-grid' }\"\u003eBlog Grid\u003c/a\u003e\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"blog-single.html\" class=\"xl\" :class=\"{ 'mk': page === 'blog-single' }\"\u003eBlog Single\u003c/a\u003e\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"signin.html\" class=\"xl\" :class=\"{ 'mk': page === 'signin' }\"\u003eSign In\u003c/a\u003e\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"signup.html\" class=\"xl\" :class=\"{ 'mk': page === 'signup' }\"\u003eSign Up\u003c/a\u003e\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"404.html\" class=\"xl\" :class=\"{ 'mk': page === '404' }\"\u003e404\u003c/a\u003e\u003c/li\u003e\n\u003c/ul\u003e\n\n\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"index.html#support\" class=\"xl\"\u003eSupport\u003c/a\u003e\u003c/li\u003e\n\u003c/ul\u003e\n\u003c/nav\u003e\n\u003cdiv class=\"tc wf ig pb no\"\u003e\n\u003cdiv class=\"pc h io pa ra\" :class=\"navigationOpen ? '!-ud-visible' : 'd'\"\u003e\n\u003clabel class=\"rc ab i\"\u003e\n\u003cinput type=\"checkbox\" :value=\"darkMode\" @change=\"darkMode = !darkMode\" class=\"pf vd yc uk h r za ab\" /\u003e\n\n\u003csvg :class=\"{ 'wn' : page === 'home', 'xh' : page === 'home' \u0026\u0026 stickyMenu }\" class=\"th om\" width=\"25\" height=\"25\" viewBox=\"0 0 25 25\" fill=\"none\" xmlns=\"http://www.w3.org/2000/svg\"\u003e\n\u003cpath d=\"M12.0908 18.6363C10.3549 18.6363 8.69 17.9467 7.46249 16.7192C6.23497 15.4916 5.54537 13.8268 5.54537 12.0908C5.54537 10.3549 6.23497 8.69 7.46249 7.46249C8.69 6.23497 10.3549 5.54537 12.0908 5.54537C13.8268 5.54537 15.4916 6.23497 16.7192 7.46249C17.9467 8.69 18.6363 10.3549 18.6363 12.0908C18.6363 13.8268 17.9467 15.4916 16.7192 16.7192C15.4916 17.9467 13.8268 18.6363 12.0908 18.6363ZM12.0908 16.4545C13.2481 16.4545 14.358 15.9947 15.1764 15.1764C15.9947 14.358 16.4545 13.2481 16.4545 12.0908C16.4545 10.9335 15.9947 9.8236 15.1764 9.00526C14.358 8.18692 13.2481 7.72718 12.0908 7.72718C10.9335 7.72718 9.8236 8.18692 9.00526 9.00526C8.18692 9.8236 7.72718 10.9335 7.72718 12.0908C7.72718 13.2481 8.18692 14.358 9.00526 15.1764C9.8236 15.9947 10.9335 16.4545 12.0908 16.4545ZM10.9999 0.0908203H13.1817V3.36355H10.9999V0.0908203ZM10.9999 20.8181H13.1817V24.0908H10.9999V20.8181ZM2.83446 4.377L4.377 2.83446L6.69082 5.14828L5.14828 6.69082L2.83446 4.37809V4.377ZM17.4908 19.0334L19.0334 17.4908L21.3472 19.8046L19.8046 21.3472L17.4908 19.0334ZM19.8046 2.83337L21.3472 4.377L19.0334 6.69082L17.4908 5.14828L19.8046 2.83446V2.83337ZM5.14828 17.4908L6.69082 19.0334L4.377 21.3472L2.83446 19.8046L5.14828 17.4908ZM24.0908 10.9999V13.1817H20.8181",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2980750933.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sat, 12 Dec 2026 04:55:08 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nLast-Modified: Fri, 10 Apr 2026 03:35:50 GMT\r\nETag: \"5230-64f12d44bb180\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encod",
      "response_received": true,
      "response_size": 21295,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33084/signin.html?id=1"
    },
    {
      "artifact_error": null,
      "body_size": 21040,
      "duration_ms": 18,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/signin.html?id=1'",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /signin.html?id=1' HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 187,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sat, 12 Dec 2026 04:55:08 GMT\r\nServer: Apache/2.4.59 (Debian)\r\nLast-Modified: Fri, 10 Apr 2026 03:35:50 GMT\r\nETag: \"5230-64f12d44bb180\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/html\r\nContent-Length: 21040\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n\u003cmeta charset=\"UTF-8\" /\u003e\n\u003cmeta http-equiv=\"X-UA-Compatible\" content=\"IE=edge\" /\u003e\n\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\" /\u003e\n\u003ctitle\u003eSign In | Base - Tailwind CSS Startup Template\u003c/title\u003e\n\u003clink rel=\"icon\" href=\"favicon.ico\"\u003e\u003clink href=\"style.css\" rel=\"stylesheet\"\u003e\u003c/head\u003e\n\u003cbody x-data=\"{ page: 'signin', 'darkMode': true, 'stickyMenu': false, 'navigationOpen': false, 'scrollTop': false }\" x-init=\"\n         darkMode = JSON.parse(localStorage.getItem('darkMode'));\n         $watch('darkMode', value =\u003e localStorage.setItem('darkMode', JSON.stringify(value)))\" :class=\"{'b eh': darkMode === true}\"\u003e\n\n\u003cheader class=\"g s r vd ya cj\" :class=\"{ 'hh sm _k dj bl ll' : stickyMenu }\" @scroll.window=\"stickyMenu = (window.pageYOffset \u003e 20) ? true : false\"\u003e\n\u003cdiv class=\"bb ze ki xn 2xl:ud-px-0 oo wf yf i\"\u003e\n\u003cdiv class=\"vd to/4 tc wf yf\"\u003e\n\u003ca href=\"index.html\"\u003e\n\u003cimg class=\"om\" src=\"images/logo-light.svg\" alt=\"Logo Light\" /\u003e\n\u003cimg class=\"xc nm\" src=\"images/logo-dark.svg\" alt=\"Logo Dark\" /\u003e\n\u003c/a\u003e\n\n\u003cbutton class=\"po rc\" @click=\"navigationOpen = !navigationOpen\"\u003e\n\u003cspan class=\"rc i pf re pd\"\u003e\n\u003cspan class=\"du-block h q vd yc\"\u003e\n\u003cspan class=\"rc i r s eh um tg te rd eb ml jl dl\" :class=\"{ 'ue el': !navigationOpen }\"\u003e\u003c/span\u003e\n\u003cspan class=\"rc i r s eh um tg te rd eb ml jl fl\" :class=\"{ 'ue qr': !navigationOpen }\"\u003e\u003c/span\u003e\n\u003cspan class=\"rc i r s eh um tg te rd eb ml jl gl\" :class=\"{ 'ue hl': !navigationOpen }\"\u003e\u003c/span\u003e\n\u003c/span\u003e\n\u003cspan class=\"du-block h q vd yc lf\"\u003e\n\u003cspan class=\"rc eh um tg ml jl el h na r ve yc\" :class=\"{ 'sd dl': !navigationOpen }\"\u003e\u003c/span\u003e\n\u003cspan class=\"rc eh um tg ml jl qr h s pa vd rd\" :class=\"{ 'sd rr': !navigationOpen }\"\u003e\u003c/span\u003e\n\u003c/span\u003e\n\u003c/span\u003e\n\u003c/button\u003e\n\n\u003c/div\u003e\n\u003cdiv class=\"vd wo/4 sd qo f ho oo wf yf\" :class=\"{ 'd hh rm sr td ud qg ug jc yh': navigationOpen }\"\u003e\n\u003cnav\u003e\n\u003cul class=\"tc _o sf yo cg ep\"\u003e\n\u003cli\u003e\u003ca href=\"index.html\" class=\"xl\" :class=\"{ 'mk': page === 'home' }\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"index.html#features\" class=\"xl\"\u003eFeatures\u003c/a\u003e\u003c/li\u003e\n\u003cli class=\"c i\" x-data=\"{ dropdown: false }\"\u003e\n\u003ca href=\"signin.html#\" class=\"xl tc wf yf bg\" @click.prevent=\"dropdown = !dropdown\" :class=\"{ 'mk': page === 'blog-grid' || page === 'blog-single' || page === 'signin' || page === 'signup' || page === '404' }\"\u003e\nPages\n\u003csvg :class=\"{ 'wh': dropdown }\" class=\"th mm we fd pf\" xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 512 512\"\u003e\n\u003cpath d=\"M233.4 406.6c12.5 12.5 32.8 12.5 45.3 0l192-192c12.5-12.5 12.5-32.8 0-45.3s-32.8-12.5-45.3 0L256 338.7 86.6 169.4c-12.5-12.5-32.8-12.5-45.3 0s-12.5 32.8 0 45.3l192 192z\" /\u003e\n\u003c/svg\u003e\n\u003c/a\u003e\n\n\u003cul class=\"a\" :class=\"{ 'tc': dropdown }\"\u003e\n\u003cli\u003e\u003ca href=\"blog-grid.html\" class=\"xl\" :class=\"{ 'mk': page === 'blog-grid' }\"\u003eBlog Grid\u003c/a\u003e\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"blog-single.html\" class=\"xl\" :class=\"{ 'mk': page === 'blog-single' }\"\u003eBlog Single\u003c/a\u003e\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"signin.html\" class=\"xl\" :class=\"{ 'mk': page === 'signin' }\"\u003eSign In\u003c/a\u003e\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"signup.html\" class=\"xl\" :class=\"{ 'mk': page === 'signup' }\"\u003eSign Up\u003c/a\u003e\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"404.html\" class=\"xl\" :class=\"{ 'mk': page === '404' }\"\u003e404\u003c/a\u003e\u003c/li\u003e\n\u003c/ul\u003e\n\n\u003c/li\u003e\n\u003cli\u003e\u003ca href=\"index.html#support\" class=\"xl\"\u003eSupport\u003c/a\u003e\u003c/li\u003e\n\u003c/ul\u003e\n\u003c/nav\u003e\n\u003cdiv class=\"tc wf ig pb no\"\u003e\n\u003cdiv class=\"pc h io pa ra\" :class=\"navigationOpen ? '!-ud-visible' : 'd'\"\u003e\n\u003clabel class=\"rc ab i\"\u003e\n\u003cinput type=\"checkbox\" :value=\"darkMode\" @change=\"darkMode = !darkMode\" class=\"pf vd yc uk h r za ab\" /\u003e\n\n\u003csvg :class=\"{ 'wn' : page === 'home', 'xh' : page === 'home' \u0026\u0026 stickyMenu }\" class=\"th om\" width=\"25\" height=\"25\" viewBox=\"0 0 25 25\" fill=\"none\" xmlns=\"http://www.w3.org/2000/svg\"\u003e\n\u003cpath d=\"M12.0908 18.6363C10.3549 18.6363 8.69 17.9467 7.46249 16.7192C6.23497 15.4916 5.54537 13.8268 5.54537 12.0908C5.54537 10.3549 6.23497 8.69 7.46249 7.46249C8.69 6.23497 10.3549 5.54537 12.0908 5.54537C13.8268 5.54537 15.4916 6.23497 16.7192 7.46249C17.9467 8.69 18.6363 10.3549 18.6363 12.0908C18.6363 13.8268 17.9467 15.4916 16.7192 16.7192C15.4916 17.9467 13.8268 18.6363 12.0908 18.6363ZM12.0908 16.4545C13.2481 16.4545 14.358 15.9947 15.1764 15.1764C15.9947 14.358 16.4545 13.2481 16.4545 12.0908C16.4545 10.9335 15.9947 9.8236 15.1764 9.00526C14.358 8.18692 13.2481 7.72718 12.0908 7.72718C10.9335 7.72718 9.8236 8.18692 9.00526 9.00526C8.18692 9.8236 7.72718 10.9335 7.72718 12.0908C7.72718 13.2481 8.18692 14.358 9.00526 15.1764C9.8236 15.9947 10.9335 16.4545 12.0908 16.4545ZM10.9999 0.0908203H13.1817V3.36355H10.9999V0.0908203ZM10.9999 20.8181H13.1817V24.0908H10.9999V20.8181ZM2

... [truncated 54709 tokens, 138348 bytes and 972 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-results-2767208813.txt",
  "request_completed_count": 16,
  "request_count": 16,
  "request_sent_count": 16,
  "response_received_count": 16,
  "status_code_distribution": {
    "200": 16
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 16 requests, concurrent=5 ===
[info] [3/16] http://127.0.0.1:33084/signup.html?id=1 -> status=200, body=21250 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/16] http://127.0.0.1:33084/signin.html?id=1' -> status=200, body=21040 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/16] http://127.0.0.1:33084/signup.html?id=1' -> status=200, body=21250 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/16] http://127.0.0.1:33084/signin.html?id=1 -> status=200, body=21040 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/16] http://127.0.0.1:33084/index.html?page=1' -> status=200, body=73628 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/16] http://127.0.0.1:33084/index.html?cat=1' -> status=200, body=73628 bytes, duration=42ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/16] http://127.0.0.1:33084/index.html?file=1 -> status=200, body=73628 bytes, duration=45ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/16] http://127.0.0.1:33084/index.html?view=1' -> status=200, body=73628 bytes, duration=56ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/16] http://127.0.0.1:33084/index.html?search=1' -> status=200, body=73628 bytes, duration=63ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/16] http://127.0.0.1:33084/index.html?q=1' -> status=200, body=73628 bytes, duration=64ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/16] http://127.0.0.1:33084/signin.html?email=1' -> status=200, body=21040 bytes, duration=60ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/16] http://127.0.0.1:33084/signin.html?user=1' -> status=200, body=21040 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [13/16] http://127.0.0.1:33084/signup.html?email=1' -> status=200, body=21250 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [14/16] http://127.0.0.1:33084/index.html?name=1' -> status=200, body=73628 bytes, duration=47ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [15/16] http://127.0.0.1:33084/index.html?item=1' -> status=200, body=73628 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [16/16] http://127.0.0.1:33084/index.html?product=1' -> status=200, body=73628 bytes, duration=47ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-results-2767208813.txt
[info] === Batch Request Summary ===
Total: 16, Sent: 16, Responses: 16, Filtered: 0, Transport errors: 0
Status distribution: map[200:16]

--- Request #1 ---
URL: http://127.0.0.1:33084/signin.html?id=1
Path: /signin.html?id=1
HTTPS: false
Status: 200
Size: 21040 bytes
Duration: 28ms
request #1 packet (preview):
GET /signin.html?id=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2980750933.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "5230-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Encod

--- Request #2 ---
URL: http://127.0.0.1:33084/signin.html?id=1'
Path: /signin.html?id=1'
HTTPS: false
Status: 200
Size: 21040 bytes
Duration: 18ms
request #2 packet (preview):
GET /signin.html?id=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-537782394.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "5230-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Encod

--- Request #3 ---
URL: http://127.0.0.1:33084/signup.html?id=1
Path: /signup.html?id=1
HTTPS: false
Status: 200
Size: 21250 bytes
Duration: 9ms
request #3 packet (preview):
GET /signup.html?id=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2618211798.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "5302-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Encod

--- Request #4 ---
URL: http://127.0.0.1:33084/signup.html?id=1'
Path: /signup.html?id=1'
HTTPS: false
Status: 200
Size: 21250 bytes
Duration: 22ms
request #4 packet (preview):
GET /signup.html?id=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1827081439.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "5302-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Encod

--- Request #5 ---
URL: http://127.0.0.1:33084/index.html?page=1'
Path: /index.html?page=1'
HTTPS: false
Status: 200
Size: 73628 bytes
Duration: 44ms
request #5 packet (preview):
GET /index.html?page=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1337216049.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "11f9c-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Enco

--- Request #6 ---
URL: http://127.0.0.1:33084/index.html?cat=1'
Path: /index.html?cat=1'
HTTPS: false
Status: 200
Size: 73628 bytes
Duration: 42ms
request #6 packet (preview):
GET /index.html?cat=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1619655938.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "11f9c-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Enco

--- Request #7 ---
URL: http://127.0.0.1:33084/index.html?file=1
Path: /index.html?file=1
HTTPS: false
Status: 200
Size: 73628 bytes
Duration: 45ms
request #7 packet (preview):
GET /index.html?file=1 HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2678436989.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "11f9c-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Enco

--- Request #8 ---
URL: http://127.0.0.1:33084/index.html?view=1'
Path: /index.html?view=1'
HTTPS: false
Status: 200
Size: 73628 bytes
Duration: 56ms
request #8 packet (preview):
GET /index.html?view=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1153205228.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "11f9c-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Enco

--- Request #9 ---
URL: http://127.0.0.1:33084/index.html?search=1'
Path: /index.html?search=1'
HTTPS: false
Status: 200
Size: 73628 bytes
Duration: 63ms
request #9 packet (preview):
GET /index.html?search=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-2483431055.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "11f9c-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Enco

--- Request #10 ---
URL: http://127.0.0.1:33084/index.html?q=1'
Path: /index.html?q=1'
HTTPS: false
Status: 200
Size: 73628 bytes
Duration: 64ms
request #10 packet (preview):
GET /index.html?q=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1295137184.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "11f9c-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Enco

--- Request #11 ---
URL: http://127.0.0.1:33084/signin.html?email=1'
Path: /signin.html?email=1'
HTTPS: false
Status: 200
Size: 21040 bytes
Duration: 60ms
request #11 packet (preview):
GET /signin.html?email=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1817615852.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "5230-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Encod

--- Request #12 ---
URL: http://127.0.0.1:33084/signin.html?user=1'
Path: /signin.html?user=1'
HTTPS: false
Status: 200
Size: 21040 bytes
Duration: 50ms
request #12 packet (preview):
GET /signin.html?user=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3186029178.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "5230-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Encod

--- Request #13 ---
URL: http://127.0.0.1:33084/signup.html?email=1'
Path: /signup.html?email=1'
HTTPS: false
Status: 200
Size: 21250 bytes
Duration: 38ms
request #13 packet (preview):
GET /signup.html?email=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3938403924.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "5302-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Encod

--- Request #14 ---
URL: http://127.0.0.1:33084/index.html?name=1'
Path: /index.html?name=1'
HTTPS: false
Status: 200
Size: 73628 bytes
Duration: 47ms
request #14 packet (preview):
GET /index.html?name=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-3830804127.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "11f9c-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Enco

--- Request #15 ---
URL: http://127.0.0.1:33084/index.html?item=1'
Path: /index.html?item=1'
HTTPS: false
Status: 200
Size: 73628 bytes
Duration: 32ms
request #15 packet (preview):
GET /index.html?item=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-699021164.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "11f9c-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Enco

--- Request #16 ---
URL: http://127.0.0.1:33084/index.html?product=1'
Path: /index.html?product=1'
HTTPS: false
Status: 200
Size: 73628 bytes
Duration: 47ms
request #16 packet (preview):
GET /index.html?product=1' HTTP/1.1
Host: 127.0.0.1:33084
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/temp/http-response-1989548622.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 04:55:08 GMT
Server: Apache/2.4.59 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
ETag: "11f9c-64f12d44bb180"
Accept-Ranges: bytes
Vary: Accept-Enco

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /signin.html?id=1 | 200 | 21040 | 28ms | 
2 | /signin.html?id=1' | 200 | 21040 | 18ms | 
3 | /signup.html?id=1 | 200 | 21250 | 9ms | 
4 | /signup.html?id=1' | 200 | 21250 | 22ms | 
5 | /index.html?page=1' | 200 | 73628 | 44ms | 
6 | /index.html?cat=1' | 200 | 73628 | 42ms | 
7 | /index.html?file=1 | 200 | 73628 | 45ms | 
8 | /index.html?view=1' | 200 | 73628 | 56ms | 
9 | /index.html?search=1' | 200 | 73628 | 63ms | 
10 | /index.html?q=1' | 200 | 73628 | 64ms | 
11 | /signin.html?email=1' | 200 | 21040 | 60ms | 
12 | /signin.html?user=1' | 200 | 21040 | 50ms | 
13 | /signup.html?email=1' | 200 | 21250 | 38ms | 
14 | /index.html?name=1' | 200 | 73628 | 47ms | 
15 | /index.html?item=1' | 200 | 73628 | 32ms | 
16 | /index.html?product=1' | 200 | 73628 | 47ms | 

[info] multi-packet summary: requests=16, sent=16, responses=16, filtered=0, errors=0, status=map[200:16]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/16_do_http_request_probe_static_page_params/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/16_do_http_request_probe_static_page_params/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/16_do_http_request_probe_static_page_params/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/16_do_http_request_probe_static_page_params/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/16_do_http_request_probe_static_page_params/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/16_do_http_request_probe_static_page_params/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-task2cc965d2-9f93-4616-afad-7f74bd6b0226_侦察与注入点定位/tool_calls/16_do_http_request_probe_static_page_params/manifest.json)
