# tiktok-listener.exe の本体。隣の listener.py を読んで動かす（そこだけの更新なら、この exe は作り直さない）
import asyncio, base64, collections, io, json, os, re, runpy, sys, threading, time  # noqa: F401
from pathlib import Path

import betterproto2  # noqa: F401
import httpx  # noqa: F401
import TikTokLive  # noqa: F401
import TikTokLive.events  # noqa: F401
import TikTokLive.events.custom_events  # noqa: F401

if __name__ == "__main__":
    runpy.run_path(str(Path(sys.executable).resolve().parent / "listener.py"), run_name="__main__")
