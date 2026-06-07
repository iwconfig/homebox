import { BaseAPI, route } from "../base";
import type { WebhookCreate, WebhookOut, WebhookUpdate } from "../types/data-contracts";

export class WebhooksAPI extends BaseAPI {
  getAll() {
    return this.http.get<WebhookOut[]>({ url: route("/webhooks") });
  }

  create(body: WebhookCreate) {
    return this.http.post<WebhookCreate, WebhookOut>({ url: route("/webhooks"), body });
  }

  update(id: string, body: WebhookUpdate) {
    return this.http.put<WebhookUpdate, WebhookOut>({ url: route(`/webhooks/${id}`), body });
  }

  delete(id: string) {
    return this.http.delete<void>({ url: route(`/webhooks/${id}`) });
  }

  test(url: string) {
    return this.http.post<{ url: string }, null>({ url: route("/webhooks/test"), body: { url } });
  }
}
