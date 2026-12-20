import { describe, expect, it } from "vitest";
import { inviteUrl, joinPath, parseInviteToken } from "./invite";

// 22 URL-safe characters: what the server makes (16 random bytes, base64url).
const TOKEN = "Xk3p9QwLm2Zt7RvB5nYhJa";

describe("parseInviteToken (task 062)", () => {
  it.each([
    ["a full link", `https://tinyhabit.club/join/${TOKEN}`],
    ["a link from any host", `https://example.org/join/${TOKEN}`],
    ["a link on localhost with a port", `http://localhost:5173/join/${TOKEN}`],
    ["an upper-case scheme", `HTTPS://tinyhabit.club/join/${TOKEN}`],
    ["a trailing slash", `https://tinyhabit.club/join/${TOKEN}/`],
    ["?auto=1", `https://tinyhabit.club/join/${TOKEN}?auto=1`],
    ["any query and a hash", `https://tinyhabit.club/join/${TOKEN}/?utm=line#top`],
    ["spaces and new lines around it", `  \n https://tinyhabit.club/join/${TOKEN} \r\n`],
    ["no scheme", `tinyhabit.club/join/${TOKEN}`],
    ["no scheme, with a port", `localhost:5173/join/${TOKEN}`],
    ["a path only", `/join/${TOKEN}`],
    ["the token alone", TOKEN],
    ["the token alone with spaces around", `  ${TOKEN}\n`],
    ["an encoded token", `https://tinyhabit.club/join/%58k3p9QwLm2Zt7RvB5nYhJa`],
  ])("reads the token from %s", (_name, input) => {
    expect(parseInviteToken(input)).toBe(TOKEN);
  });

  it("keeps - and _ in a token", () => {
    expect(parseInviteToken("https://tinyhabit.club/join/a-b_c-d_e-f_g-h_i-j_")).toBe(
      "a-b_c-d_e-f_g-h_i-j_",
    );
  });

  it.each([
    ["nothing", ""],
    ["only spaces", "   \n "],
    ["plain words", "สวัสดี ชวนมาเข้า Club"],
    ["a word that is too short to be a token", "hello"],
    ["a link without /join/", `https://tinyhabit.club/clubs/${TOKEN}`],
    ["a link with no token", "https://tinyhabit.club/join/"],
    ["a link with no token and no slash", "https://tinyhabit.club/join"],
    ["a link to the home page", "https://tinyhabit.club/"],
    ["extra path segments after the token", `https://tinyhabit.club/join/${TOKEN}/extra`],
    ["extra path segments before /join", `https://tinyhabit.club/x/join/${TOKEN}`],
    ["a javascript: link", `javascript:alert(1)//join/${TOKEN}`],
    ["a javascript: link with the token", `javascript:alert('${TOKEN}')`],
    ["a data: link", `data:text/html,<script>/join/${TOKEN}</script>`],
    ["an ftp link", `ftp://tinyhabit.club/join/${TOKEN}`],
    ["a protocol-relative link", `//evil.example/join/${TOKEN}`],
    ["a link with a login in it", `https://user:pw@tinyhabit.club/join/${TOKEN}`],
    [
      "a token with characters that are not allowed",
      "https://tinyhabit.club/join/abc$def<script>ghij",
    ],
    ["an encoded slash in the token", `https://tinyhabit.club/join/abc%2F..%2Fdef${TOKEN}`],
    ["a broken % escape", `https://tinyhabit.club/join/%E0%A4%A${TOKEN}`],
    ["two links", `https://a.club/join/${TOKEN} https://b.club/join/${TOKEN}`],
    ["a message around the link", `ชวนมาเข้า https://tinyhabit.club/join/${TOKEN} นะ`],
    ["a very long token", `https://tinyhabit.club/join/${"a".repeat(300)}`],
  ])("rejects %s", (_name, input) => {
    expect(parseInviteToken(input)).toBeNull();
  });
});

describe("joinPath", () => {
  it("is the in-app join page of the token", () => {
    expect(joinPath(TOKEN)).toBe(`/join/${TOKEN}`);
  });
});

describe("inviteUrl and parseInviteToken", () => {
  it("read back what the link generator wrote", () => {
    expect(parseInviteToken(inviteUrl(TOKEN, "https://tinyhabit.club"))).toBe(TOKEN);
  });
});
