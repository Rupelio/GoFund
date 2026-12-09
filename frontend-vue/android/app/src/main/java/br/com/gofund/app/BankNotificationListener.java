package br.com.gofund.app;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.os.Build;
import android.os.Bundle;
import android.service.notification.NotificationListenerService;
import android.service.notification.StatusBarNotification;
import android.util.Log;

import androidx.core.app.NotificationCompat;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.text.SimpleDateFormat;
import java.util.Arrays;
import java.util.Date;
import java.util.HashSet;
import java.util.Locale;
import java.util.Set;
import java.util.TimeZone;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * Listens strictly to whitelisted Brazilian bank apps when explicitly authorized
 * by the user. Personal messaging apps (WhatsApp, SMS, social media) are ignored
 * locally on-device and never read or transmitted.
 *
 * Uses permanent X-Inbox-Token authentication (with JWT fallback) and persists
 * failed background deliveries into a local retry queue so notifications arriving
 * during Doze, network switches, or backend cold-starts are never lost.
 */
public class BankNotificationListener extends NotificationListenerService {
    private static final String TAG = "GoFundBankListener";
    public static final String PREFS_NAME = "gofund_bank_capture";
    public static final String KEY_TOKEN = "jwt_token";
    public static final String KEY_INBOX_TOKEN = "inbox_token";
    public static final String KEY_API_BASE = "api_base";
    public static final String KEY_ENABLED = "capture_enabled";
    public static final String KEY_PACKAGES = "enabled_packages";
    public static final String KEY_CONNECTED = "listener_connected";
    public static final String KEY_EVENTS_SEEN = "events_seen_count";
    public static final String KEY_LAST_PKG = "last_event_pkg";
    public static final String KEY_LAST_STATUS = "last_event_status";
    public static final String KEY_LAST_TIME = "last_event_time";
    public static final String KEY_LAST_PREVIEW = "last_event_preview";
    public static final String KEY_PENDING_QUEUE = "pending_inbox_queue";
    private static final String CHANNEL_ID = "gofund_inbox";
    private static final int MAX_QUEUE_SIZE = 50;

    private static final Set<String> HARDCODED_BANK_WHITELIST = new HashSet<>(Arrays.asList(
        "com.nu.production",
        "br.com.intermedium",
        "com.itau",
        "com.itaucard.activity",
        "com.itau.iti",
        "com.bradesco",
        "br.com.bradesco.cartoes",
        "br.com.bradesco.next",
        "com.santander.app",
        "br.com.santander.way",
        "br.com.bb.android",
        "br.com.bb.ourocard",
        "br.com.gabba.Caixa",
        "br.gov.caixa.tem",
        "br.gov.caixa.cartoes",
        "com.c6bank.app",
        "com.mercadopago.wallet",
        "com.picpay",
        "br.com.xp.carteira",
        "com.btg.pactual.banking",
        "com.btg.pactual.digital.mobile"
    ));

    private static final Object QUEUE_LOCK = new Object();
    private static final ExecutorService SHARED_EXECUTOR = Executors.newSingleThreadExecutor();
    private static volatile BankNotificationListener activeInstance;

    public static int scanActiveBankNotifications() {
        BankNotificationListener inst = activeInstance;
        if (inst == null) return -1;
        try {
            StatusBarNotification[] active = inst.getActiveNotifications();
            if (active == null) return 0;
            int scanned = 0;
            for (StatusBarNotification sbn : active) {
                if (sbn != null && sbn.getPackageName() != null && HARDCODED_BANK_WHITELIST.contains(sbn.getPackageName())) {
                    inst.onNotificationPosted(sbn);
                    scanned++;
                }
            }
            return scanned;
        } catch (Exception e) {
            Log.w(TAG, "Failed scanning active notifications", e);
            return -1;
        }
    }

    public static int getPendingQueueCount(Context ctx) {
        if (ctx == null) return 0;
        synchronized (QUEUE_LOCK) {
            try {
                SharedPreferences prefs = ctx.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE);
                JSONArray arr = new JSONArray(prefs.getString(KEY_PENDING_QUEUE, "[]"));
                return arr.length();
            } catch (Exception e) {
                return 0;
            }
        }
    }

    public static void flushPendingQueue(Context ctx) {
        if (ctx == null) return;
        final Context appCtx = ctx.getApplicationContext();
        SHARED_EXECUTOR.execute(() -> flushPendingQueueSync(appCtx));
    }

    @Override
    public void onListenerConnected() {
        super.onListenerConnected();
        activeInstance = this;
        getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
            .edit()
            .putBoolean(KEY_CONNECTED, true)
            .apply();
        Log.i(TAG, "BankNotificationListener connected to Android NotificationManager");
        // Flush any queued items from Doze/offline and check active bank notifications on reconnect
        flushPendingQueue(getApplicationContext());
        SHARED_EXECUTOR.execute(() -> {
            try {
                scanActiveBankNotifications();
            } catch (Exception ignored) {
                // Ignore transient scan errors on bind
            }
        });
    }

    @Override
    public void onListenerDisconnected() {
        super.onListenerDisconnected();
        if (activeInstance == this) {
            activeInstance = null;
        }
        getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
            .edit()
            .putBoolean(KEY_CONNECTED, false)
            .apply();
        Log.w(TAG, "BankNotificationListener disconnected");
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
            try {
                requestRebind(new ComponentName(this, BankNotificationListener.class));
            } catch (Exception ignored) {
                // System will rebind when permitted
            }
        }
    }

    @Override
    public void onTaskRemoved(Intent rootIntent) {
        super.onTaskRemoved(rootIntent);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
            try {
                requestRebind(new ComponentName(this, BankNotificationListener.class));
            } catch (Exception ignored) {
                // Keep service bound even when task is swiped away on MIUI/HyperOS
            }
        }
    }

    private static void recordDiagnosticStatic(Context ctx, String pkg, String status, String preview) {
        if (ctx == null) return;
        try {
            SharedPreferences prefs = ctx.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE);
            int seen = prefs.getInt(KEY_EVENTS_SEEN, 0) + 1;
            SimpleDateFormat fmt = new SimpleDateFormat("dd/MM HH:mm:ss", Locale.getDefault());
            String safePreview = preview == null ? "" : (preview.length() > 90 ? preview.substring(0, 90) + "..." : preview);
            prefs.edit()
                .putBoolean(KEY_CONNECTED, activeInstance != null || prefs.getBoolean(KEY_CONNECTED, false))
                .putInt(KEY_EVENTS_SEEN, seen)
                .putString(KEY_LAST_PKG, pkg != null ? pkg : "")
                .putString(KEY_LAST_STATUS, status != null ? status : "")
                .putString(KEY_LAST_TIME, fmt.format(new Date()))
                .putString(KEY_LAST_PREVIEW, safePreview)
                .apply();
        } catch (Exception ignored) {
            // Never crash on diagnostic logging
        }
    }

    @Override
    public void onNotificationPosted(StatusBarNotification sbn) {
        if (sbn == null) return;
        activeInstance = this;
        final String pkg = sbn.getPackageName();
        if (pkg == null || !HARDCODED_BANK_WHITELIST.contains(pkg)) {
            return;
        }

        Notification notification = sbn.getNotification();
        if (notification == null || notification.extras == null) return;

        // Ignore Android group summary container notifications
        if ((notification.flags & Notification.FLAG_GROUP_SUMMARY) != 0) {
            return;
        }

        Bundle extras = notification.extras;
        CharSequence titleCs = extras.getCharSequence(Notification.EXTRA_TITLE);
        CharSequence bigTextCs = extras.getCharSequence(Notification.EXTRA_BIG_TEXT);
        CharSequence textCs = extras.getCharSequence(Notification.EXTRA_TEXT);

        final String title = titleCs != null ? titleCs.toString().trim() : "";
        String body = bigTextCs != null && bigTextCs.length() > 0
            ? bigTextCs.toString().trim()
            : (textCs != null ? textCs.toString().trim() : "");

        if (body.isEmpty()) {
            CharSequence[] lines = extras.getCharSequenceArray(Notification.EXTRA_TEXT_LINES);
            if (lines != null && lines.length > 0) {
                body = lines[lines.length - 1] != null ? lines[lines.length - 1].toString().trim() : "";
            }
        }

        if (title.isEmpty() && body.isEmpty()) return;

        SharedPreferences prefs = getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE);
        if (!prefs.getBoolean(KEY_ENABLED, false)) {
            recordDiagnosticStatic(this, pkg, "captura_desativada_no_app", title + ": " + body);
            return;
        }
        final String inboxToken = prefs.getString(KEY_INBOX_TOKEN, "");
        final String jwtToken = prefs.getString(KEY_TOKEN, "");
        if ((inboxToken == null || inboxToken.trim().isEmpty()) && (jwtToken == null || jwtToken.trim().isEmpty())) {
            recordDiagnosticStatic(this, pkg, "sem_token_login", title + ": " + body);
            return;
        }

        Set<String> enabledPackages = prefs.getStringSet(KEY_PACKAGES, null);
        if (enabledPackages != null && !enabledPackages.isEmpty() && !enabledPackages.contains(pkg)) {
            recordDiagnosticStatic(this, pkg, "banco_desmarcado_na_whitelist", title);
            return;
        }

        String combinedLower = (title + " " + body).toLowerCase(Locale.ROOT);

        // Ignore market price alerts & marketing promos (e.g. "BTC caiu 3,1%... está valendo R$...")
        boolean isNoisePromo = combinedLower.contains("está valendo")
            || combinedLower.contains("esta valendo")
            || combinedLower.contains("caiu ")
            || combinedLower.contains("subiu ")
            || combinedLower.contains("conheça um seguro")
            || combinedLower.contains("conheca um seguro")
            || combinedLower.contains("promoção")
            || combinedLower.contains("promocao")
            || combinedLower.contains("indique e ganhe")
            || combinedLower.contains("pré-aprovad")
            || combinedLower.contains("pre-aprovad");

        if (isNoisePromo) {
            recordDiagnosticStatic(this, pkg, "ignorado_alerta_ou_promo", title);
            return;
        }

        boolean looksFinancial = combinedLower.contains("r$")
            || combinedLower.contains("compra")
            || combinedLower.contains("pix")
            || combinedLower.contains("transfer")
            || combinedLower.contains("pagamento")
            || combinedLower.contains("aprovad")
            || combinedLower.contains("recebeu")
            || combinedLower.contains("recebid")
            || combinedLower.contains("fatura")
            || combinedLower.contains("débito")
            || combinedLower.contains("debito")
            || combinedLower.contains("crédito")
            || combinedLower.contains("credito");

        if (!looksFinancial) {
            recordDiagnosticStatic(this, pkg, "ignorado_sem_valor_financeiro", title);
            return;
        }

        final long postTime = sbn.getPostTime() > 0 ? sbn.getPostTime() : System.currentTimeMillis();
        final String finalBody = body;
        final Context appCtx = getApplicationContext();

        SHARED_EXECUTOR.execute(() -> {
            // First try flushing older queued items if any
            flushPendingQueueSync(appCtx);
            int status = sendWithRetry(appCtx, pkg, title, finalBody, postTime);
            if (status == HttpURLConnection.HTTP_CREATED) {
                showClassifyNotificationStatic(appCtx, title, finalBody);
            } else if (shouldQueueForRetry(status)) {
                enqueuePendingItem(appCtx, pkg, title, finalBody, postTime);
            }
        });
    }

    private static boolean shouldQueueForRetry(int httpStatus) {
        // Queue on network error (-1), auth error (401 until next app sync), rate limit (429), or server 5xx
        return httpStatus < 0 || httpStatus == 401 || httpStatus == 408 || httpStatus == 429 || httpStatus >= 500;
    }

    private static void enqueuePendingItem(Context ctx, String pkg, String title, String body, long postTimeMs) {
        synchronized (QUEUE_LOCK) {
            try {
                SharedPreferences prefs = ctx.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE);
                JSONArray arr = new JSONArray(prefs.getString(KEY_PENDING_QUEUE, "[]"));
                long minuteBucket = postTimeMs / 60000L;
                String key = pkg + "|" + title + "|" + body + "|" + minuteBucket;
                for (int i = 0; i < arr.length(); i++) {
                    JSONObject existing = arr.optJSONObject(i);
                    if (existing != null && key.equals(existing.optString("k", ""))) {
                        return; // Already queued
                    }
                }
                JSONObject item = new JSONObject();
                item.put("k", key);
                item.put("pkg", pkg);
                item.put("title", title);
                item.put("body", body);
                item.put("postTime", postTimeMs);
                arr.put(item);

                // Cap queue size by keeping most recent items
                while (arr.length() > MAX_QUEUE_SIZE) {
                    JSONArray trimmed = new JSONArray();
                    for (int i = 1; i < arr.length(); i++) {
                        trimmed.put(arr.get(i));
                    }
                    arr = trimmed;
                }
                prefs.edit().putString(KEY_PENDING_QUEUE, arr.toString()).apply();
            } catch (Exception e) {
                Log.w(TAG, "Failed enqueuing pending bank notification", e);
            }
        }
    }

    private static void flushPendingQueueSync(Context ctx) {
        JSONArray snapshot;
        synchronized (QUEUE_LOCK) {
            try {
                SharedPreferences prefs = ctx.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE);
                snapshot = new JSONArray(prefs.getString(KEY_PENDING_QUEUE, "[]"));
            } catch (Exception e) {
                return;
            }
        }
        if (snapshot.length() == 0) return;

        JSONArray remaining = new JSONArray();
        boolean networkBlocked = false;
        for (int i = 0; i < snapshot.length(); i++) {
            JSONObject item = snapshot.optJSONObject(i);
            if (item == null) continue;
            if (networkBlocked) {
                remaining.put(item);
                continue;
            }
            String pkg = item.optString("pkg", "");
            String title = item.optString("title", "");
            String body = item.optString("body", "");
            long postTime = item.optLong("postTime", System.currentTimeMillis());

            int status = sendOnce(ctx, pkg, title, body, postTime);
            if (status == HttpURLConnection.HTTP_CREATED) {
                showClassifyNotificationStatic(ctx, title, body);
            } else if (shouldQueueForRetry(status)) {
                remaining.put(item);
                if (status < 0 || status == 401) {
                    // Stop hammering while offline or awaiting token sync
                    networkBlocked = true;
                }
            }
            // HTTP 200 (duplicate), 400, 422 are terminal and dropped cleanly from queue
        }

        synchronized (QUEUE_LOCK) {
            try {
                SharedPreferences prefs = ctx.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE);
                prefs.edit().putString(KEY_PENDING_QUEUE, remaining.toString()).apply();
            } catch (Exception ignored) {
                // Ignore save error
            }
        }
    }

    private static int sendWithRetry(Context ctx, String pkg, String title, String body, long postTimeMs) {
        int status = sendOnce(ctx, pkg, title, body, postTimeMs);
        if (!shouldQueueForRetry(status) || status == 401) {
            return status;
        }
        // Second attempt after short pause (handles Fly.io wake-up or brief Wi-Fi/4G handoff)
        try {
            Thread.sleep(3500L);
        } catch (InterruptedException ie) {
            Thread.currentThread().interrupt();
            return status;
        }
        return sendOnce(ctx, pkg, title, body, postTimeMs);
    }

    private static int sendOnce(Context ctx, String pkg, String title, String body, long postTimeMs) {
        SharedPreferences prefs = ctx.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE);
        String apiBase = prefs.getString(KEY_API_BASE, "https://gestao-api.fly.dev");
        String inboxToken = prefs.getString(KEY_INBOX_TOKEN, "");
        String jwtToken = prefs.getString(KEY_TOKEN, "");

        if ((inboxToken == null || inboxToken.trim().isEmpty()) && (jwtToken == null || jwtToken.trim().isEmpty())) {
            recordDiagnosticStatic(ctx, pkg, "sem_token_login", title);
            return 401;
        }

        HttpURLConnection conn = null;
        try {
            String base = apiBase.endsWith("/") ? apiBase.substring(0, apiBase.length() - 1) : apiBase;
            URL url = new URL(base + "/api/inbox/ingest");
            conn = (HttpURLConnection) url.openConnection();
            conn.setRequestMethod("POST");
            conn.setConnectTimeout(20000);
            conn.setReadTimeout(20000);
            conn.setDoOutput(true);
            conn.setRequestProperty("Content-Type", "application/json; charset=UTF-8");

            // Prefer permanent X-Inbox-Token (never expires in background); keep Bearer JWT as fallback
            if (inboxToken != null && !inboxToken.trim().isEmpty()) {
                conn.setRequestProperty("X-Inbox-Token", inboxToken.trim());
            } else {
                conn.setRequestProperty("Authorization", "Bearer " + jwtToken.trim());
            }

            SimpleDateFormat iso = new SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss'Z'", Locale.US);
            iso.setTimeZone(TimeZone.getTimeZone("UTC"));

            JSONObject payload = new JSONObject();
            payload.put("sourceApp", pkg);
            payload.put("packageName", pkg);
            payload.put("title", title);
            payload.put("body", body);
            payload.put("receivedAt", iso.format(new Date(postTimeMs)));

            byte[] out = payload.toString().getBytes(StandardCharsets.UTF_8);
            try (OutputStream os = conn.getOutputStream()) {
                os.write(out);
            }

            int status = conn.getResponseCode();
            recordDiagnosticStatic(ctx, pkg, "HTTP " + status, title + " — " + body);
            return status;
        } catch (Exception e) {
            Log.w(TAG, "Failed to forward bank notification to GoFund API", e);
            recordDiagnosticStatic(ctx, pkg, "fila_offline: " + e.getClass().getSimpleName(), title);
            return -1;
        } finally {
            if (conn != null) {
                conn.disconnect();
            }
        }
    }

    private static void showClassifyNotificationStatic(Context ctx, String title, String body) {
        try {
            NotificationManager nm = (NotificationManager) ctx.getSystemService(Context.NOTIFICATION_SERVICE);
            if (nm == null) return;

            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                NotificationChannel ch = new NotificationChannel(
                    CHANNEL_ID,
                    "Gastos Capturados",
                    NotificationManager.IMPORTANCE_HIGH
                );
                ch.setDescription("Notificações para classificar compras bancárias capturadas pelo GoFund.");
                nm.createNotificationChannel(ch);
            }

            Intent openIntent = new Intent(ctx, MainActivity.class);
            openIntent.setFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_CLEAR_TOP);
            int flags = PendingIntent.FLAG_UPDATE_CURRENT;
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
                flags |= PendingIntent.FLAG_IMMUTABLE;
            }
            PendingIntent pi = PendingIntent.getActivity(ctx, 1001, openIntent, flags);

            String preview = body.isEmpty() ? title : body;
            NotificationCompat.Builder builder = new NotificationCompat.Builder(ctx, CHANNEL_ID)
                .setSmallIcon(R.mipmap.ic_launcher)
                .setContentTitle("Nova movimentação capturada pelo GoFund")
                .setContentText(preview)
                .setStyle(new NotificationCompat.BigTextStyle().bigText(preview + "\nToque para classificar em 1 toque."))
                .setPriority(NotificationCompat.PRIORITY_HIGH)
                .setAutoCancel(true)
                .setContentIntent(pi);

            nm.notify((int) (System.currentTimeMillis() & 0x7FFFFFFF), builder.build());
        } catch (Exception e) {
            Log.w(TAG, "Could not display local GoFund inbox notification", e);
        }
    }

    @Override
    public void onDestroy() {
        super.onDestroy();
        if (activeInstance == this) {
            activeInstance = null;
        }
    }
}
