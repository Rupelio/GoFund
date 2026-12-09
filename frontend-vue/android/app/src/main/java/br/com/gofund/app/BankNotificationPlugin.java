package br.com.gofund.app;

import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.os.Build;
import android.provider.Settings;
import android.service.notification.NotificationListenerService;

import androidx.core.app.NotificationManagerCompat;

import com.getcapacitor.JSArray;
import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;

import java.util.HashSet;
import java.util.List;
import java.util.Set;

@CapacitorPlugin(name = "BankNotificationBridge")
public class BankNotificationPlugin extends Plugin {

    private boolean isAccessGranted(Context ctx) {
        Set<String> enabled = NotificationManagerCompat.getEnabledListenerPackages(ctx);
        return enabled != null && enabled.contains(ctx.getPackageName());
    }

    private void tryRequestRebind(Context ctx) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N && isAccessGranted(ctx)) {
            try {
                NotificationListenerService.requestRebind(
                    new ComponentName(ctx, BankNotificationListener.class)
                );
            } catch (Exception ignored) {
                // Ignore if system refuses rebind right now
            }
        }
    }

    @PluginMethod
    public void isPermissionGranted(PluginCall call) {
        JSObject res = new JSObject();
        res.put("granted", isAccessGranted(getContext()));
        call.resolve(res);
    }

    @PluginMethod
    public void openNotificationListenerSettings(PluginCall call) {
        Intent intent = new Intent(Settings.ACTION_NOTIFICATION_LISTENER_SETTINGS);
        intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        getContext().startActivity(intent);
        call.resolve();
    }

    @PluginMethod
    public void requestRebind(PluginCall call) {
        tryRequestRebind(getContext());
        JSObject res = new JSObject();
        res.put("ok", true);
        res.put("granted", isAccessGranted(getContext()));
        call.resolve(res);
    }

    @PluginMethod
    public void scanActiveNotifications(PluginCall call) {
        BankNotificationListener.flushPendingQueue(getContext());
        int count = BankNotificationListener.scanActiveBankNotifications();
        JSObject res = new JSObject();
        res.put("connected", count >= 0);
        res.put("scanned", Math.max(0, count));
        res.put("pendingQueue", BankNotificationListener.getPendingQueueCount(getContext()));
        call.resolve(res);
    }

    @PluginMethod
    public void flushPendingQueue(PluginCall call) {
        Context ctx = getContext();
        int before = BankNotificationListener.getPendingQueueCount(ctx);
        BankNotificationListener.flushPendingQueue(ctx);
        JSObject res = new JSObject();
        res.put("ok", true);
        res.put("pendingBefore", before);
        call.resolve(res);
    }

    @PluginMethod
    public void getDiagnostics(PluginCall call) {
        Context ctx = getContext();
        SharedPreferences prefs = ctx.getSharedPreferences(
            BankNotificationListener.PREFS_NAME,
            Context.MODE_PRIVATE
        );
        Set<String> pkgs = prefs.getStringSet(BankNotificationListener.KEY_PACKAGES, null);
        String token = prefs.getString(BankNotificationListener.KEY_TOKEN, "");
        String inboxToken = prefs.getString(BankNotificationListener.KEY_INBOX_TOKEN, "");

        JSObject res = new JSObject();
        res.put("granted", isAccessGranted(ctx));
        res.put("connected", prefs.getBoolean(BankNotificationListener.KEY_CONNECTED, false));
        res.put("captureEnabled", prefs.getBoolean(BankNotificationListener.KEY_ENABLED, false));
        res.put("hasToken", (inboxToken != null && !inboxToken.trim().isEmpty()) || (token != null && !token.trim().isEmpty()));
        res.put("hasInboxToken", inboxToken != null && !inboxToken.trim().isEmpty());
        res.put("pendingQueue", BankNotificationListener.getPendingQueueCount(ctx));
        res.put("packageCount", pkgs != null ? pkgs.size() : 0);
        res.put("eventsSeen", prefs.getInt(BankNotificationListener.KEY_EVENTS_SEEN, 0));
        res.put("lastPkg", prefs.getString(BankNotificationListener.KEY_LAST_PKG, ""));
        res.put("lastStatus", prefs.getString(BankNotificationListener.KEY_LAST_STATUS, ""));
        res.put("lastTime", prefs.getString(BankNotificationListener.KEY_LAST_TIME, ""));
        res.put("lastPreview", prefs.getString(BankNotificationListener.KEY_LAST_PREVIEW, ""));
        call.resolve(res);
    }

    @PluginMethod
    public void configure(PluginCall call) {
        String token = call.getString("token", "");
        String inboxToken = call.getString("inboxToken", "");
        String apiBase = call.getString("apiBase", "https://gestao-api.fly.dev");
        boolean captureEnabled = Boolean.TRUE.equals(call.getBoolean("captureEnabled", false));
        JSArray packagesArr = call.getArray("enabledPackages");

        Set<String> packageSet = new HashSet<>();
        if (packagesArr != null) {
            try {
                List<String> list = packagesArr.toList();
                for (Object item : list) {
                    if (item != null) {
                        String val = item.toString().trim();
                        if (!val.isEmpty()) packageSet.add(val);
                    }
                }
            } catch (Exception ignored) {
                // Keep empty set fallback
            }
        }

        Context ctx = getContext();
        SharedPreferences prefs = ctx.getSharedPreferences(
            BankNotificationListener.PREFS_NAME,
            Context.MODE_PRIVATE
        );
        prefs.edit()
            .putString(BankNotificationListener.KEY_TOKEN, token != null ? token : "")
            .putString(BankNotificationListener.KEY_INBOX_TOKEN, inboxToken != null ? inboxToken : "")
            .putString(BankNotificationListener.KEY_API_BASE, apiBase != null ? apiBase : "https://gestao-api.fly.dev")
            .putBoolean(BankNotificationListener.KEY_ENABLED, captureEnabled)
            .putStringSet(BankNotificationListener.KEY_PACKAGES, packageSet)
            .apply();

        boolean hasAnyAuth = (inboxToken != null && !inboxToken.trim().isEmpty())
            || (token != null && !token.trim().isEmpty());
        if (captureEnabled && hasAnyAuth) {
            tryRequestRebind(ctx);
            BankNotificationListener.flushPendingQueue(ctx);
        }

        JSObject res = new JSObject();
        res.put("ok", true);
        call.resolve(res);
    }
}
