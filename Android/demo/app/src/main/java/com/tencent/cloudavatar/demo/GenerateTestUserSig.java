package com.tencent.cloudavatar.demo;

import android.text.TextUtils;
import android.util.Base64;

import org.json.JSONException;
import org.json.JSONObject;

import java.nio.charset.Charset;
import java.util.Arrays;
import java.util.zip.Deflater;

import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;

/**
 * 在**本机**算 userSig —— 只为跑通 demo。
 *
 * ⚠️⚠️ **不要把它用到生产里。** 把 SecretKey 打进客户端等于把密钥公开出去，
 *    别人拿到就能盗用你的云流量。正确做法是把这段计算放到你的业务服务器上，
 *    客户端需要 userSig 时向服务端要。
 *
 * 参考：https://cloud.tencent.com/document/product/269/32688#Server
 */
public final class GenerateTestUserSig {

    private static final int EXPIRETIME = 604800;   // 7 天

    private GenerateTestUserSig() {}

    public static String genTestUserSig(int sdkAppId, String userId, String secretKey) {
        return genTLSSignature(sdkAppId, userId, EXPIRETIME, secretKey);
    }

    private static String genTLSSignature(long sdkappid, String userId, long expire, String priKeyContent) {
        if (TextUtils.isEmpty(priKeyContent)) return "";

        long currTime = System.currentTimeMillis() / 1000;
        JSONObject sigDoc = new JSONObject();
        try {
            sigDoc.put("TLS.ver", "2.0");
            sigDoc.put("TLS.identifier", userId);
            sigDoc.put("TLS.sdkappid", sdkappid);
            sigDoc.put("TLS.expire", expire);
            sigDoc.put("TLS.time", currTime);
        } catch (JSONException e) {
            return "";
        }

        String sig = hmacsha256(sdkappid, userId, currTime, expire, priKeyContent);
        if (sig.length() == 0) return "";
        try {
            sigDoc.put("TLS.sig", sig);
        } catch (JSONException e) {
            return "";
        }

        Deflater compressor = new Deflater();
        compressor.setInput(sigDoc.toString().getBytes(Charset.forName("UTF-8")));
        compressor.finish();
        byte[] compressedBytes = new byte[2048];
        int compressedBytesLength = compressor.deflate(compressedBytes);
        compressor.end();
        return new String(base64EncodeUrl(Arrays.copyOfRange(compressedBytes, 0, compressedBytesLength)));
    }

    private static String hmacsha256(long sdkappid, String userId, long currTime,
                                     long expire, String priKeyContent) {
        String contentToBeSigned = "TLS.identifier:" + userId + "\n"
                + "TLS.sdkappid:" + sdkappid + "\n"
                + "TLS.time:" + currTime + "\n"
                + "TLS.expire:" + expire + "\n";
        try {
            Mac hmac = Mac.getInstance("HmacSHA256");
            hmac.init(new SecretKeySpec(priKeyContent.getBytes("UTF-8"), "HmacSHA256"));
            byte[] byteSig = hmac.doFinal(contentToBeSigned.getBytes("UTF-8"));
            return Base64.encodeToString(byteSig, Base64.NO_WRAP);
        } catch (Exception e) {
            return "";
        }
    }

    /** URL 安全的 base64：+ → *、/ → -、= → _ */
    private static byte[] base64EncodeUrl(byte[] input) {
        byte[] base64 = Base64.encode(input, Base64.NO_WRAP);
        for (int i = 0; i < base64.length; ++i) {
            switch (base64[i]) {
                case '+': base64[i] = '*'; break;
                case '/': base64[i] = '-'; break;
                case '=': base64[i] = '_'; break;
                default: break;
            }
        }
        return base64;
    }
}
