import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import i18n from "i18next";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
} from "vitest";
import { apiUrl, loggedIn, success } from "../test/api";
import type { Proposal } from "../types/chat";
import { App } from "./App";
import "./i18n";
import { router } from "./router";

const server = setupServer();
beforeAll(() => {
  server.listen({ onUnhandledFrame: "error" });
  // jsdom has none.
  Element.prototype.scrollIntoView = () => Promise.resolve();
});
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const TEXT = {
  th: {
    title: "บันทึกงวด Fixed cost",
    saved: "บันทึกแล้ว",
    cancelled: "ยกเลิกแล้ว",
    confirm: "ยืนยัน",
    cancel: "ยกเลิก",
    edit: "แก้ไข",
    unpaid: "ยังไม่จ่าย",
    paid: "จ่ายแล้ว",
    month: "มีนาคม 2569",
    date: "30 มี.ค. 2569",
  },
  en: {
    title: "Record Fixed cost",
    saved: "Saved",
    cancelled: "Cancelled",
    confirm: "Confirm",
    cancel: "Cancel",
    edit: "Edit",
    unpaid: "Unpaid",
    paid: "Paid",
    month: "March 2026",
    date: "Mar 30, 2026",
  },
};

const paged = (data: unknown[]) =>
  HttpResponse.json({
    status: 200,
    code: "SUCCESS",
    message: "OK",
    data,
    meta: {
      page: 1,
      pageSize: 100,
      totalItems: data.length,
      totalPages: Math.ceil(data.length / 100),
    },
    traceId: "t",
  });

const card: Proposal = {
  id: "p1",
  entity: "occurrence",
  action: "create",
  status: "pending",
  requiresSecondConfirmation: false,
  after: {
    month: "2026-03",
    date: "2026-03-30",
    items: [{ fixedCostId: "f1", amount: "350.50", paid: false }],
  },
};

describe.each(["th", "en"] as const)(
  "The card that records an Occurrence in %s",
  (language) => {
    const text = TEXT[language];
    let cards: Proposal[];
    let resolved: { verb: string; body: string }[];

    beforeEach(async () => {
      resolved = [];
      cards = [card];
      await i18n.changeLanguage(language);
      server.use(
        loggedIn,
        http.get(apiUrl("/consent"), () =>
          success({ currentVersion: "1", accepted: true }),
        ),
        http.get(apiUrl("/llm-settings"), () =>
          success({
            provider: "openaiCompatible",
            baseUrl: "http://localhost/v1",
            model: "m",
            hasApiKey: false,
          }),
        ),
        http.get(apiUrl("/categories"), () => paged([])),
        http.get(apiUrl("/payment-methods"), () => paged([])),
        http.get(apiUrl("/conversations"), () => paged([])),
        http.get(apiUrl("/fixed-costs"), () =>
          paged([
            { id: "f1", name: "Internet", amount: "400.00", active: true },
          ]),
        ),
        http.get(apiUrl("/conversations/:id/messages"), () =>
          paged([
            {
              id: "m1",
              role: "assistant",
              content: "",
              proposals: cards,
              createdAt: "2026-12-11T03:00:00Z",
            },
          ]),
        ),
        http.post(
          apiUrl("/proposals/:id/:verb"),
          async ({ request, params }) => {
            resolved.push({
              verb: String(params.verb),
              body: await request.text(),
            });
            cards = [
              {
                ...cards[0],
                status: params.verb === "confirm" ? "confirmed" : "cancelled",
              },
            ];
            return success(cards[0]);
          },
        ),
      );
      await router.navigate(`/chat/${crypto.randomUUID()}`);
    });

    async function show() {
      const user = userEvent.setup();
      render(<App />);
      return {
        user,
        group: await screen.findByRole("group", { name: text.title }),
      };
    }

    it("shows the Fixed cost, the Month, the amount, the date and the Paid Status", async () => {
      const { group } = await show();
      expect(await within(group).findByText("Internet")).toBeTruthy();
      expect(within(group).getByText(text.month)).toBeTruthy();
      expect(within(group).getByText(/350\.50/)).toBeTruthy();
      expect(within(group).getByText(text.date)).toBeTruthy();
      expect(within(group).getByText(text.unpaid)).toBeTruthy();
      // There is nothing to edit.
      expect(
        within(group).queryByRole("button", { name: text.edit }),
      ).toBeNull();
    });

    it("records the Occurrence only when it is confirmed", async () => {
      const { user, group } = await show();
      expect(resolved).toEqual([]);
      await user.click(
        within(group).getByRole("button", { name: text.confirm }),
      );
      expect(await screen.findByText(text.saved)).toBeTruthy();
      expect(resolved).toEqual([{ verb: "confirm", body: "" }]);
    });

    it("drops the card on cancel", async () => {
      const { user, group } = await show();
      await user.click(
        within(group).getByRole("button", { name: text.cancel }),
      );
      expect(await screen.findByText(text.cancelled)).toBeTruthy();
      expect(resolved).toEqual([{ verb: "cancel", body: "" }]);
    });
  },
);
