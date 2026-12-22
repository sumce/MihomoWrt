import assert from "node:assert/strict";
import test from "node:test";
import { requireWeb, withService } from "./service.mjs";
const { chromium } = requireWeb("playwright-core");

test("built Vue page works with the real loopback API", async () => {
  await withService(async (url) => {
    const browser = await chromium.launch({
      executablePath: process.env.CHROMIUM_PATH || undefined,
    });
    try {
      const page = await browser.newPage({
        viewport: { width: 1440, height: 1000 },
      });
      page.setDefaultTimeout(6000);
      const errors = [];
      page.on("pageerror", (e) => errors.push(e.message));
      await page.goto(url);
      const button = (name) => page.getByRole("button", { name, exact: true });
      const variant = page.getByLabel("替换订阅 A 的本地样本");
      const fixed = page.getByLabel("固定节点", { exact: true });
      const first = page.getByLabel("IPv4 地址 1");
      const second = page.getByLabel("IPv4 地址 2");
      const sync = async (id) => {
        await variant.selectOption(id);
        await Promise.all([
          page.waitForResponse((r) => r.url().endsWith("/samples/A")),
          button("替换并同步").click(),
        ]);
        await page.waitForFunction(
          () => !document.querySelector("#sample").disabled,
        );
      };
      await button("WAN2").waitFor();
      const old = await fixed.inputValue();
      assert.equal(
        await fixed.locator("option").filter({ hasText: "香港 01" }).count(),
        2,
      );
      await button("添加地址").click();
      await second.fill("bad");
      await button("保存并模拟应用").click();
      await page.getByText(/第 2 项需要有效/).waitFor();
      await second.fill("172.19.3.2/30");
      await button("保存并模拟应用").click();
      await page.getByText(/主机资源冲突/).waitFor();
      await second.fill("192.0.2.1/30");
      await button("保存并模拟应用").click();
      await page.getByText("已保存并通过模拟验证").waitFor();
      await page.reload();
      assert.equal(await second.inputValue(), "192.0.2.1/30");
      await button("WAN3").click();
      await page.getByText(/动态筛选 · 名称包含/).waitFor();
      await page.getByLabel("当前实例").selectOption("lab");
      await button("WAN4").waitFor();
      assert.equal(await first.inputValue(), "172.19.3.1/30");
      await page.getByLabel("当前实例").selectOption("prod");
      await sync("removed");
      await button("重选并模拟验证").waitFor();
      await sync("base");
      assert.equal(await fixed.inputValue(), "");
      await fixed.selectOption(old);
      await button("重选并模拟验证").click();
      await button("保存并模拟应用").waitFor();
      await sync("broken");
      await page.getByText(/保留上次有效快照/).waitFor();
      await page.setViewportSize({ width: 375, height: 812 });
      assert.ok(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
      );
      assert.deepEqual(errors, []);
    } finally {
      await browser.close();
    }
  });
});
