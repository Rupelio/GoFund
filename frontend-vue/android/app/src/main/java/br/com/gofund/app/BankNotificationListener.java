package br.com.gofund.app;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.os.Build;
import android.os.Bundle;
import android.service.notification.NotificationListenerService;
import android.service.notification.StatusBarNotification;
import android.util.Log;

import androidx.core.app.NotificationCompat;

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
 */
public class BankNotificationListener extends NotificationListenerService {
    private static final String TAG = "GoFundBankListener";
    public static final String PREFS_NAME = "gofund_bank_capture";
    public static final String KEY_TOKEN = "jwt_token";
    public static final String KEY_API_BASE = "api_base";
    public static final String KEY_ENABLED = "capture_enabled";
    public static final String KEY_PACKAGES = "enabled_packages";
    private static final String CHANNEL_ID = "gofund_inbox";

    private static final Set<String> HARDCODED_BANK_WHITELIST = new HashSet<>(Arrays.asList(
        "com.nu.production",
        "br.com.intermedium",
        "com.itau",
        "com.bradesco",
        "com.santander.app",
        "br.com.bb.android",
        "br.com.gabba.Caixa",
        "com.c6bank.app",
        "com.mercadopago.wallet",
        "com.picpay",
        "br.com.xp.carteira",
        "com.btg.pactual.digital.mobile"
    ));

    private final ExecutorService executor = Executors.newSingleThreadExecutor();

    @Override
    public void onNotificationPosted(StatusBarNotification sbn) {
        if (sbn == null) return;
        final String pkg = sbn.getPackageName();
        if (pkg == null || !HARDCODED_BANK_WHITELIST.contains(pkg)) {
            return;
        }

        SharedPreferences prefs = getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE);
        if (!prefs.getBoolean(KEY_ENABLED, false)) {
            return;
        }
        final String token = prefs.getString(KEY_TOKEN, "");
        if (token == null || token.trim().isEmpty()) {
            return;
        }

        Set<String> enabledPackages = prefs.getStringSet(KEY_PACKAGES, null);
        if (enabledPackages != null && !enabledPackages.isEmpty() && !enabledPackages.contains(pkg)) {
            return;
        }

        Notification notification = sbn.getNotification();
        if (notification == null || notification.extras == null) return;

        Bundle extras = notification.extras;
        CharSequence titleCs = extras.getCharSequence(Notification.EXTRA_TITLE);
        CharSequence bigTextCs = extras.getCharSequence(Notification.EXTRA_BIG_TEXT);
        CharSequence textCs = extras.getCharSequence(Notification.EXTRA_TEXT);

        final String title = titleCs != null ? titleCs.toString().trim() : "";
        final String body = bigTextCs != null && bigTextCs.length() > 0
            ? bigTextCs.toString().trim()
            : (textCs != null ? textCs.toString().trim() : "");

        if (title.isEmpty() && body.isEmpty()) return;

        String combinedLower = (title + " " + body).toLowerCase(Locale.ROOT);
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
            return;
        }

        final String apiBase = prefs.getString(KEY_API_BASE, "https://gestao-api.fly.dev");
        final long postTime = sbn.getPostTime() > 0 ? sbn.getPostTime() : System.currentTimeMillis();

        executor.execute(() -> sendToGoFundApi(apiBase, token, pkg, title, body, postTime));
    }

    private void sendToGoFundApi(String apiBase, String token, String pkg, String title, String body, long postTimeMs) {
        HttpURLConnection conn = null;
        try {
            String base = apiBase.endsWith("/") ? apiBase.substring(0, apiBase.length() - 1) : apiBase;
            URL url = new URL(base + "/api/inbox/ingest");
            conn = (HttpURLConnection) url.openConnection();
            conn.setRequestMethod("POST");
            conn.setConnectTimeout(10000);
            conn.setReadTimeout(10000);
            conn.setDoOutput(true);
            conn.setRequestProperty("Content-Type", "application/json; charset=UTF-8");
            conn.setRequestProperty("Authorization", "Bearer " + token);

            SimpleDateFormat iso = new SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss'Z'", Locale.US);
            iso.setTimeZone(TimeZone.getTimeZone("UTC"));

            JSONObject payload = new JSONObject();
            payload.put("packageName", pkg);
            payload.put("title", title);
            payload.put("body", body);
            payload.put("receivedAt", iso.format(new Date(postTimeMs)));

            byte[] out = payload.toString().getBytes(StandardCharsets.UTF_8);
            try (OutputStream os = conn.getOutputStream()) {
                os.write(out);
            }

            int status = conn.getResponseCode();
            if (status == HttpURLConnection.HTTP_CREATED) {
                showClassifyNotification(title, body);
            }
        } catch (Exception e) {
            Log.w(TAG, "Failed to forward bank notification to GoFund API", e);
        } finally {
            if (conn != null) {
                conn.disconnect();
            }
        }
    }

    private void showClassifyNotification(String title, String body) {
        try {
            NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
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

            Intent openIntent = new Intent(this, MainActivity.class);
            openIntent.setFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_CLEAR_TOP);
            int flags = PendingIntent.FLAG_UPDATE_CURRENT;
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
                flags |= PendingIntent.FLAG_IMMUTABLE;
            }
            PendingIntent pi = PendingIntent.getActivity(this, 1001, openIntent, flags);

            String preview = body.isEmpty() ? title : body;
            NotificationCompat.Builder builder = new NotificationCompat.Builder(this, CHANNEL_ID)
                .setSmallIcon(R.mipmap.ic_launcher)
                .setContentTitle("Novo gasto capturado pelo GoFund")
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
        executor.shutdownNow();
    }
}
