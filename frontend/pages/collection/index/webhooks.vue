<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import { Button } from "@/components/ui/button";
  import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
  import { useDialog } from "~/components/ui/dialog-provider";
  import { badgeVariants } from "@/components/ui/badge";
  import FormCheckbox from "~/components/Form/Checkbox.vue";
  import FormTextField from "~/components/Form/TextField.vue";
  import MdiWebhook from "~icons/mdi/webhook";
  import MdiPencil from "~icons/mdi/pencil";
  import MdiDelete from "~icons/mdi/delete";
  import type { WebhookCreate, WebhookOut, WebhookUpdate } from "~/lib/api/types/data-contracts";
  import { DialogID } from "~/components/ui/dialog-provider/utils";

  definePageMeta({
    middleware: ["auth"],
  });

  const { t } = useI18n();
  const api = useUserApi();
  const { openDialog, closeDialog } = useDialog();
  const confirm = useConfirm();

  useHead({ title: `HomeBox | ${t("collection.tabs.webhooks")}` });

  const webhooks = useAsyncData(async () => {
    const { data } = await api.webhooks.getAll();
    return data;
  });

  const targetID = ref("");
  const webhook = ref<WebhookCreate | null>(null);

  const openWebhookDialog = (v: WebhookOut | null) => {
    if (v) {
      targetID.value = v.id;
      webhook.value = {
        name: v.name,
        url: v.url,
        events: [...v.events],
        isActive: v.isActive,
        secret: v.secret,
      };
    } else {
      targetID.value = "";
      webhook.value = {
        name: "",
        url: "",
        events: [],
        isActive: true,
        secret: "",
      };
    }

    openDialog(DialogID.CreateWebhook);
  };

  const createWebhook = async () => {
    if (!webhook.value) return;

    if (targetID.value) {
      await editWebhook();
      return;
    }

    const result = await api.webhooks.create({
      name: webhook.value.name,
      url: webhook.value.url,
      events: webhook.value.events,
      isActive: webhook.value.isActive ?? true,
      secret: webhook.value.secret || "",
    });

    if (result.error) {
      toast.error(t("collection.webhooks.toast.failed_create_webhook"));
    }

    webhook.value = null;
    closeDialog(DialogID.CreateWebhook);
    await webhooks.refresh();
  };

  const editWebhook = async () => {
    if (!webhook.value || !targetID.value) return;

    const body: WebhookUpdate = {
      name: webhook.value.name,
      url: webhook.value.url,
      events: webhook.value.events,
      isActive: webhook.value.isActive ?? true,
      secret: webhook.value.secret || "",
    };

    const result = await api.webhooks.update(targetID.value, body);

    if (result.error) {
      toast.error(t("collection.webhooks.toast.failed_update_webhook"));
    }

    webhook.value = null;
    targetID.value = "";
    closeDialog(DialogID.CreateWebhook);
    await webhooks.refresh();
  };

  const deleteWebhook = async (id: string) => {
    const result = await confirm.open(t("collection.webhooks.delete_webhook_confirm"));

    if (result.isCanceled) return;

    const { error } = await api.webhooks.delete(id);

    if (error) {
      toast.error(t("collection.webhooks.toast.failed_delete_webhook"));
    } else {
      await webhooks.refresh();
    }
  };

  const testWebhook = async () => {
    if (!webhook.value) return;

    const { error } = await api.webhooks.test(webhook.value.url);

    if (error) {
      toast.error(t("collection.webhooks.toast.failed_test_webhook"));
    } else {
      toast.success(t("collection.webhooks.toast.webhook_test_success"));
    }
  };

  const toggleEvent = (event: string) => {
    if (!webhook.value) return;
    const events = [...(webhook.value.events ?? [])];
    const idx = events.indexOf(event);
    if (idx >= 0) {
      events.splice(idx, 1);
    } else {
      events.push(event);
    }
    webhook.value.events = events;
  };

  const validEvents = [
    { key: "item.created", labelKey: "collection.webhooks.webhook_events.created" },
    { key: "item.updated", labelKey: "collection.webhooks.webhook_events.updated" },
    { key: "item.deleted", labelKey: "collection.webhooks.webhook_events.deleted" },
  ];
</script>

<template>
  <div class="space-y-4">
    <Dialog :dialog-id="DialogID.CreateWebhook">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{{ $t("collection.webhooks.webhook_modal", { type: !!targetID }) }}</DialogTitle>
        </DialogHeader>

        <form @submit.prevent="createWebhook">
          <template v-if="webhook">
            <FormTextField v-model="webhook.name" :label="$t('global.name')" class="mb-2" />
            <FormTextField v-model="webhook.url" :label="$t('profile.url')" class="mb-2" />
            <FormTextField v-model="webhook.secret" :label="$t('global.password')" class="mb-4" />

            <p class="mb-2 text-sm font-medium">{{ $t("profile.notifiers_sub") }}</p>
            <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <div v-for="evt in validEvents" :key="evt.key" class="flex items-center space-x-2">
                <FormCheckbox
                  :id="evt.key"
                  :model-value="webhook.events.includes(evt.key)"
                  :label="$t(evt.labelKey)"
                  @update:model-value="toggleEvent(evt.key)"
                />
              </div>
            </div>
          </template>

          <DialogFooter class="mt-6">
            <Button variant="outline" type="button" :disabled="!webhook?.url" @click="testWebhook">
              {{ $t("profile.test") }}
            </Button>
            <Button type="submit">
              {{ targetID ? $t("global.save") : $t("global.create") }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <div class="rounded-md border bg-card p-4">
      <header class="mb-2 flex items-center gap-2">
        <MdiWebhook class="-mt-1" />
        <div>
          <h2 class="text-lg font-semibold">{{ $t("collection.tabs.webhooks") }}</h2>
          <p class="text-sm text-muted-foreground">{{ $t("collection.webhooks.webhooks_sub") }}</p>
        </div>
      </header>

      <div v-if="webhooks.data.value" class="mx-1 divide-y rounded-md border">
        <p v-if="webhooks.data.value.length === 0" class="p-2 text-center text-sm">
          {{ $t("collection.webhooks.no_webhooks") }}
        </p>
        <article v-for="w in webhooks.data.value" v-else :key="w.id" class="p-2">
          <div class="flex flex-wrap items-center gap-2">
            <p class="mr-auto text-lg">{{ w.name }}</p>
            <div class="flex items-center gap-1">
              <Button variant="ghost" size="icon" @click="openWebhookDialog(w)">
                <MdiPencil class="size-4" />
              </Button>
              <Button variant="ghost" size="icon" class="text-destructive" @click="deleteWebhook(w.id)">
                <MdiDelete class="size-4" />
              </Button>
            </div>
          </div>
          <div class="flex flex-wrap justify-between py-1 text-sm">
            <p class="text-muted-foreground">
              {{ w.url }}
            </p>
            <p>
              <span v-if="w.isActive" :class="badgeVariants()">{{ $t("profile.active") }}</span>
              <span v-else :class="badgeVariants({ variant: 'destructive' })">{{ $t("profile.inactive") }}</span>
            </p>
          </div>
          <div class="mt-1 flex flex-wrap gap-1">
            <span
              v-for="evt in w.events"
              :key="evt"
              class="inline-flex items-center rounded-full bg-primary/10 px-2.5 py-0.5 text-xs font-medium text-primary"
            >
              {{ evt }}
            </span>
          </div>
        </article>
      </div>

      <div class="mt-4">
        <Button variant="secondary" size="sm" @click="openWebhookDialog(null)">
          {{ $t("global.create") }}
        </Button>
      </div>
    </div>
  </div>
</template>
