# TikTok LIVE の知らせを受け取り、1行ずつ JSON で親（BougaiElevator.exe）に渡す
import asyncio, json, os, sys, threading, time
from io import BytesIO

sys.stdout.reconfigure(encoding="utf-8")


def out(event, **data):
    sys.stdout.write(json.dumps({"event": event, "data": data}, ensure_ascii=False) + "\n")
    sys.stdout.flush()


def status(text, ok=False):
    out("status", text=text, ok=ok)


def g(obj, *names, default=None):
    for n in names:
        cur = obj
        for part in n.split("."):
            cur = getattr(cur, part, None)
            if cur is None:
                break
        else:
            return cur
    return default


def num(v, d=0):
    try:
        return int(v)
    except (TypeError, ValueError):
        return d


def watch_parent():
    # 親が終わると標準入力が閉じる。そのとき一緒に終わる
    try:
        while sys.stdin.buffer.read(1):
            pass
    finally:
        os._exit(0)


SEEN, PROG = {}, {}


def dup(event):
    mid = g(event, "common.msg_id", "base_message.message_id")
    if not mid:
        return False
    if mid in SEEN:
        return True
    SEEN[mid] = 1
    if len(SEEN) > 20000:
        for k in list(SEEN)[:10000]:
            del SEEN[k]
    return False


def name_of(event):
    u = g(event, "user")
    return str(g(u, "nickname", default="") or g(u, "display_id", "unique_id", default="") or "だれか")


def on_gift(event):
    if dup(event):
        return
    gift = g(event, "gift")
    streak = num(g(gift, "type")) == 1
    end = bool(num(g(event, "repeat_end")))
    total = max(1, num(g(event, "repeat_count"), 1))
    group = g(event, "group_id")
    add = total
    if streak:
        if group in (None, 0, "0", ""):
            if not end:
                return
        else:
            # 連打の途中でも、増えた分だけをすぐ渡す
            key = (str(g(event, "user.id", default="")), num(g(gift, "id")), str(group))
            add = total - PROG.get(key, 0)
            if add <= 0:
                return
            PROG[key] = total
            if len(PROG) > 5000:
                for k in list(PROG)[:2500]:
                    del PROG[k]
    urls = g(gift, "image.m_urls", "image.url_list", "image.urls", default=None) or []
    out("gift", giftId=str(num(g(gift, "id")) or num(g(event, "gift_id"))), image=str(urls[0]) if urls else "",
        giftName=str(g(gift, "name", default="") or ""), diamondCount=num(g(gift, "diamond_count")),
        repeatCount=add, nickname=name_of(event))


def find_gifts(raw):
    found = {}

    def image(d):
        for k in ("image", "icon", "preview_image"):
            v = d.get(k)
            if isinstance(v, dict):
                for lk in ("url_list", "urlList", "m_urls", "urls"):
                    if isinstance(v.get(lk), list) and v[lk]:
                        return str(v[lk][0])
        return ""

    def walk(x):
        if isinstance(x, dict):
            coins = x.get("diamond_count", x.get("diamondCount"))
            if num(x.get("id")) and isinstance(x.get("name"), str) and x["name"] and coins is not None:
                found[num(x["id"])] = {"id": str(x["id"]), "name": x["name"], "coins": num(coins), "image": image(x)}
            for v in x.values():
                walk(v)
        elif isinstance(x, list):
            for v in x:
                walk(v)
    walk(raw)
    return found


async def gift_list(lang):
    from TikTokLive import TikTokLiveClient
    web = TikTokLiveClient(unique_id="@tiktok").web
    try:
        # ギフトの名前の言葉は Accept-Language で決まる
        web._httpx.headers["Accept-Language"] = f"{lang},{lang[:2]};q=0.9"
        for k in ("app_language", "webcast_language", "browser_language"):
            web.params[k] = lang
        for k in ("region", "priority_region"):
            web.params[k] = "JP"
    except Exception:
        pass
    try:
        return find_gifts(await asyncio.wait_for(web.fetch_gift_list(), 25))
    finally:
        try:
            await web.close()
        except Exception:
            pass


async def gifts():
    try:
        ja = await gift_list("ja-JP")
        try:
            en = await gift_list("en-US")
        except Exception:
            en = {}
        for k, v in en.items():
            if k in ja:
                ja[k]["en"] = v["name"]
            else:
                ja[k] = v
        if not ja:
            raise RuntimeError("empty")
        out("gifts", list=sorted(ja.values(), key=lambda v: (v["coins"], v["name"])))
    except Exception as e:
        out("gifts", list=[], error=type(e).__name__)


async def main(uid):
    try:
        import betterproto2

        # TikTokLive 7.0.1 の読み取り不具合をさける（引数名のぶつかり）
        def parse(cls, _raw_bytes_in):
            with BytesIO(_raw_bytes_in) as _raw_stream_in:
                return cls().load(_raw_stream_in)
        betterproto2.Message.parse = classmethod(parse)
    except Exception:
        pass
    try:
        from TikTokLive import TikTokLiveClient
        import TikTokLive.events as ev
    except Exception as e:
        status("TikTokとつなぐ部品が読めません：" + type(e).__name__)
        return
    short = 0
    while True:
        client = TikTokLiveClient(unique_id="@" + uid)
        heard = {"t": time.time(), "on": False}

        @client.on(ev.ConnectEvent)
        async def _c(event):
            heard["on"], heard["t"] = True, time.time()
            status(f"@{uid} の配信につながりました。ギフトを待っています。", True)

        def safe(fn):
            async def run(event):
                heard["t"] = time.time()
                try:
                    fn(event)
                except Exception as e:
                    out("log", text="知らせの読み取りエラー：" + type(e).__name__)
            return run

        client.add_listener(ev.GiftEvent, safe(on_gift))
        client.add_listener(ev.LikeEvent, safe(lambda e: None if dup(e) else out("like", likeCount=num(g(e, "count")))))
        client.add_listener(ev.FollowEvent, safe(lambda e: None if dup(e) else out("follow", nickname=name_of(e))))
        try:
            from TikTokLive.events.custom_events import WebsocketResponseEvent
            client.add_listener(WebsocketResponseEvent, safe(lambda e: None))
            watch = True
        except Exception:
            watch = False

        try:
            live = await asyncio.wait_for(client.is_live(), 20)
        except Exception:
            live = None          # 確かめられないときは、つないでみる
        if live is False:
            status(f"@{uid} の配信が始まるのを待っています。始まると自動でつながります。")
            try:
                await client.web.close()
            except Exception:
                pass
            await asyncio.sleep(10)
            continue
        status(f"@{uid} につないでいます…")
        began, wait = time.time(), 10
        conn = None
        try:
            conn = asyncio.ensure_future(client.connect(fetch_room_info=False, fetch_gift_info=False))
            while not conn.done():
                await asyncio.wait({conn}, timeout=20)
                if not conn.done() and watch and heard["on"] and time.time() - heard["t"] > 180:
                    status("知らせが止まったので、つなぎ直します。")
                    try:
                        await asyncio.wait_for(client.disconnect(), 15)
                    except Exception:
                        pass
                    conn.cancel()
                    break
            if conn.done() and not conn.cancelled():
                conn.result()
            status(f"@{uid} の配信が終わったか、切れました。また始まると自動でつながります。")
        except asyncio.CancelledError:
            pass
        except Exception as e:
            n = type(e).__name__
            if "Offline" in n:
                status(f"@{uid} の配信が始まるのを待っています。始まると自動でつながります。")
            elif "NotFound" in n:
                status(f"@{uid} が見つかりません。TikTok IDを確かめてください。")
            elif "AgeRestricted" in n:
                status("18歳以上限定の配信なので、つなげませんでした。")
            else:
                status(f"つながりませんでした（{n}）。少し待ってやり直します。")
        if time.time() - began < 30:
            short += 1
            wait = min(120, 15 * 2 ** min(short - 1, 3))
        else:
            short = 0
        await asyncio.sleep(wait)


if __name__ == "__main__":
    if sys.argv[1:] == ["--check"]:
        import TikTokLive
        import TikTokLive.events as ev
        TikTokLive.TikTokLiveClient(unique_id="@check")
        print("CHECK OK", ev.GiftEvent.__name__, ev.LikeEvent.__name__, ev.FollowEvent.__name__)
        sys.exit(0)
    if sys.argv[1:] == ["--gifts"]:
        asyncio.run(gifts())
        sys.exit(0)
    threading.Thread(target=watch_parent, daemon=True).start()
    asyncio.run(main(sys.argv[1]))
