<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import { Button } from "@/components/ui/button";
  import { Dialog, DialogScrollContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
  import { useDialog } from "@/components/ui/dialog-provider";
  import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from "@/components/ui/tooltip";
  import { badgeVariants } from "@/components/ui/badge";
  import FormCheckbox from "~/components/Form/Checkbox.vue";
  import FormTextField from "~/components/Form/TextField.vue";
  import DateTime from "@/components/global/DateTime.vue";
  import MdiWebhook from "~icons/mdi/webhook";
  import MdiDelete from "~icons/mdi/delete";
  import MdiPencil from "~icons/mdi/pencil";
  import { DialogID } from "~/components/ui/dialog-provider/utils";
  import type { WebhookCreate, WebhookOut, WebhookUpdate } from "~~/lib/api/types/data-contracts";

  definePageMeta({
    middleware: ["auth"],
  });

  const { t } = useI18n();

  useHead({ title: `HomeBox | ${t("collection.tabs.webhooks")}` });

  const api = useUserApi();
  const confirm = useConfirm();
  const { openDialog, closeDialog } = useDialog();

  const webhooks = useAsyncData(async () => {
    const { data } = await api.webhooks.getAll();
    return data;
  });

  const targetID = ref("");
  const webhook = ref<WebhookCreate | null>(null);

  const openWebhookDialog = (v: WebhookOut | null) => {
    targetID.value = v ? v.id : "";

    if (v) {
      webhook.value = {
        name: v.name,
        url: v.url,
        events: [...v.events],
        isActive: v.isActive,
        secret: v.secret,
      };
    } else {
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
      toast.error(t("profile.toast.failed_create_webhook"));
    }

    webhook.value = null;
    closeDialog(DialogID.CreateWebhook);
    await webhooks.refresh();
  };

  const editWebhook = async () => {
    if (!webhook.value) return;

    const body: WebhookUpdate = {
      name: webhook.value.name,
      url: webhook.value.url,
      events: webhook.value.events,
      isActive: webhook.value.isActive ?? true,
      secret: webhook.value.secret || "",
    };

    const result = await api.webhooks.update(targetID.value, body);

    if (result.error) {
      toast.error(t("profile.toast.failed_update_webhook"));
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
      toast.error(t("profile.toast.failed_delete_webhook"));
      return;
    }

    await webhooks.refresh();
  };

  const testWebhook = async () => {
    if (!webhook.value?.url) return;

    const { error } = await api.webhooks.test(webhook.value.url);

    if (error) {
      toast.error(t("profile.toast.failed_test_webhook"));
    } else {
      toast.success(t("profile.toast.webhook_test_success"));
    }
  };

  const toggleEvent = (event: string) => {
    if (!webhook.value) return;
    const events = webhook.value.events ?? [];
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
      <DialogScrollContent>
        <DialogHeader>
          <DialogTitle>{{ $t("collection.webhooks.webhook_modal", { type: webhook != null }) }}</DialogTitle>
        </DialogHeader>

        <form @submit.prevent="createWebhook">
          <template v-if="webhook">
            <FormTextField v-model="webhook.name" :label="$t('global.name')" class="mb-2" />
            <FormTextField v-model="webhook.url" :label="$t('profile.url')" class="mb-2" />
            <FormTextField
              v-model="webhook.secret"
              :label="$t('profile.secret')"
              class="mb-2"
              placeholder="Optional signing secret"
            />
            <div class="mb-2">
              <label class="text-sm font-medium">{{ $t("global.events") }}</label>
              <div class="mt-1 flex flex-col gap-1">
              <FormCheckbox
                v-for="evt in validEvents"
                :key="evt.key"
                :model-value="(webhook?.events ?? []).includes(evt.key)"
                :label="$t(evt.labelKey)"
                @update:model-value="toggleEvent(evt.key)"
              />
              </div>
            </div>
            <div class="max-w-[100px]">
              <FormCheckbox v-model:model-value="webhook.isActive" :label="$t('profile.enabled')" />
            </div>
          </template>
          <div class="mt-4 flex justify-between gap-2">
            <DialogFooter class="flex w-full">
              <Button variant="secondary" :disabled="!webhook?.url" type="button" @click="testWebhook">
                {{ $t("profile.test") }}
              </Button>
              <div class="grow" />
              <Button type="submit">{{ $t("global.submit") }}</Button>
            </DialogFooter>
          </div>
        </form>
      </DialogScrollContent>
    </Dialog>

    <div class="rounded-md border bg-card p-4">
      <header class="mb-2 flex items-center gap-2">
        <MdiWebhook class="-mt-1" />
        <div>
          <h2 class="text-lg font-semibold">{{ $t("collection.tabs.webhooks") }}</h2>
          <p class="text-sm text-muted-foreground">{{ $t("collection.tabs.webhooks_sub") }}</p>
        </div>
      </header>

      <div v-if="webhooks.data.value" class="mx-1 divide-y rounded-md border">
        <p v-if="webhooks.data.value.length === 0" class="p-2 text-center text-sm">
          {{ $t("collection.webhooks.no_webhooks") }}
        </p>
        <article v-for="w in webhooks.data.value" v-else :key="w.id" class="p-2">
          <div class="flex flex-wrap items-center gap-2">
            <p class="mr-auto text-lg">{{ w.name }}</p>
            <p class="text-sm text-muted-foreground">
              {{ w.url }}
            </p>
            <TooltipProvider :delay-duration="0" class="flex justify-end gap-2">
              <Tooltip>
                <TooltipTrigger>
                  <Button variant="destructive" size="icon" @click="deleteWebhook(w.id)">
                    <MdiDelete />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>{{ $t("global.delete") }}</TooltipContent>
              </Tooltip>
              <Tooltip>
                <TooltipTrigger>
                  <Button variant="outline" size="icon" @click="openWebhookDialog(w)">
                    <MdiPencil />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>{{ $t("global.edit") }}</TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </div>
          <div class="flex flex-wrap justify-between py-1 text-sm">
            <p class="flex flex-wrap items-center gap-2">
              <span v-if="w.isActive" :class="badgeVariants()">{{ $t("profile.active") }}</span>
              <span v-else :class="badgeVariants({ variant: 'destructive' })">{{ $t("profile.inactive") }}</span>
              <span class="text-muted-foreground">{{ w.events.join(", ") }}</span>
            </p>
            <p>
              {{ $t("global.created") }}
              <DateTime format="relative" datetime-type="time" :date="w.createdAt" />
            </p>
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
