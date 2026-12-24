function FindProxyForURL(url, host) {
    if (host === "localhost" || host === "127.0.0.1" || host === "::1" || host === "[::1]")
        return "DIRECT";
    return "SOCKS5 127.0.0.1:1080; DIRECT";
}
