package br.com.gofund.app;

import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.provider.Settings;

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

    @PluginMethod
    public void isPermissionGranted(PluginCall call) {
        Context ctx = getContext();
        Set<String> enabled = NotificationManagerCompat.getEnabledListenerPackages(ctx);
        boolean granted = enabled != null && enabled.contains(ctx.getPackageName());

        JSObject res = new JSObject();
        res.put("granted", granted);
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
    public void configure(PluginCall call) {
        String token = call.getString("token", "");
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

        SharedPreferences prefs = getContext().getSharedPreferences(
            BankNotificationListener.PREFS_NAME,
            Context.MODE_PRIVATE
        );
        prefs.edit()
            .putString(BankNotificationListener.KEY_TOKEN, token != null ? token : "")
            .putString(BankNotificationListener.KEY_API_BASE, apiBase != null ? apiBase : "https://gestao-api.fly.dev")
            .putBoolean(BankNotificationListener.KEY_ENABLED, captureEnabled)
            .putStringSet(BankNotificationListener.KEY_PACKAGES, packageSet)
            .apply();

        JSObject res = new JSObject();
        res.put("ok", true);
        call.resolve(res);
    }
}
