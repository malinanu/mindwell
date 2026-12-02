-- +goose Up
-- TODO(MW-Q-03): Confirm final confidentiality, telehealth, PDPA, and crisis disclosure wording with Sri Lankan legal & clinical advisors before production launch.
INSERT INTO consent_documents (kind, version, locale, title, body_md)
VALUES
    -- English (en)
    (
        'terms', 1, 'en',
        'Terms of Service (v1)',
        'By creating a MindWell Sri Lanka account, you confirm that you are 18 years of age or older and agree to use the platform respectfully for online counselling, therapy, or coaching.'
    ),
    (
        'privacy', 1, 'en',
        'Privacy & PDPA Notice (v1)',
        'Your intake responses, messages, and clinical records are encrypted at rest and processed in accordance with the Sri Lanka Personal Data Protection Act No. 9 of 2022. You may export or request erasure of your data at any time.'
    ),
    (
        'telehealth', 1, 'en',
        'Telehealth Informed Consent (v1)',
        'Online sessions are delivered over encrypted video, voice, or text. Session audio and video are never recorded by default. You may switch practitioners or withdraw consent at any time.'
    ),
    (
        'emergency_notice', 1, 'en',
        'Emergency & Crisis Support Notice (v1)',
        'MindWell is not an emergency service. If you are in immediate danger or experiencing thoughts of self-harm, please call 1333 (CCCline), 1926 (National Mental Health Helpline), 011 269 2909 (Sumithrayo), 1990 (Suwa Seriya), or 119.'
    ),

    -- Sinhala (si)
    (
        'terms', 1, 'si',
        'සේවා කොන්දේසි (v1)',
        'MindWell Sri Lanka ගිණුමක් සෑදීමෙන් ඔබ වයස අවුරුදු 18 හෝ ඊට වැඩි බව තහවුරු කරන අතර, මාර්ගගත උපදේශන හා ප්‍රතිකාර සේවා ගෞරවාන්විතව භාවිතා කිරීමට එකඟ වේ.'
    ),
    (
        'privacy', 1, 'si',
        'පෞද්ගලිකත්ව සහ PDPA දැන්වීම (v1)',
        'ඔබගේ තොරතුරු, පණිවිඩ සහ සායනික වාර්තා සංකේතනය කර ශ්‍රී ලංකා 2022 අංක 9 දරණ පුද්ගලික දත්ත ආරක්ෂණ පනතට අනුකූලව සුරැකේ. ඕනෑම අවස්ථාවක ඔබගේ දත්ත ලබා ගැනීමට හෝ මැකීමට ඉල්ලීම් කළ හැක.'
    ),
    (
        'telehealth', 1, 'si',
        'ටෙලිහෙල්ත් දැනුවත් කැමැත්ත (v1)',
        'මාර්ගගත සැසි සංකේතනය කළ වීඩියෝ, හඬ හෝ පණිවිඩ හරහා පැවැත්වේ. පෙරනිමියෙන් කිසිදු ශ්‍රව්‍ය හෝ දෘශ්‍ය පටිගත කිරීමක් සිදු නොවේ. ඔබට ඕනෑම විටෙක උපදේශකවරයා මාරු කිරීමට හෝ කැමැත්ත ඉවත් කර ගැනීමට හැක.'
    ),
    (
        'emergency_notice', 1, 'si',
        'හදිසි සහ අර්බුද සහාය දැන්වීම (v1)',
        'MindWell හදිසි ප්‍රතිචාර සේවාවක් නොවේ. ඔබ හදිසි අවදානමක සිටී නම් කරුණාකර 1333 (CCCline), 1926 (ජාතික මානසික සෞඛ්‍ය උපකාරක අංකය), 011 269 2909 (සුමිත්‍රයෝ), 1990 (සුව සැරිය), හෝ 119 අමතන්න.'
    ),

    -- Tamil (ta)
    (
        'terms', 1, 'ta',
        'சேவை விதிமுறைகள் (v1)',
        'MindWell Sri Lanka கணக்கை உருவாக்குவதன் மூலம், நீங்கள் 18 வயது அல்லது அதற்கு மேற்பட்டவர் என்பதை உறுதிப்படுத்துகிறீர்கள் மற்றும் இணையவழி ஆலோசனை சேவைகளை மரியாதையுடன் பயன்படுத்த ஒப்புக்கொள்கிறீர்கள்.'
    ),
    (
        'privacy', 1, 'ta',
        'தனியுரிமை மற்றும் PDPA அறிவிப்பு (v1)',
        'உங்கள் தகவல்கள், செய்திகள் மற்றும் மருத்துவ பதிவுகள் குறியாக்கம் செய்யப்பட்டு இலங்கை தனிநபர் தரவுப் பாதுகாப்புச் சட்டம் (2022 ஆம் ஆண்டின் 9 ஆம் இலக்கம்) இன்படி பாதுகாக்கப்படுகின்றன. எந்த நேரத்திலும் உங்கள் தரவைப் பெறவோ நீக்கவோ கோரலாம்.'
    ),
    (
        'telehealth', 1, 'ta',
        'தொலைமருத்துவ தகவலறிந்த ஒப்புதல் (v1)',
        'இணையவழி அமர்வுகள் குறியாக்கம் செய்யப்பட்ட வீடியோ, குரல் அல்லது உரை மூலம் நடைபெறும். இயல்பாக ஒலி அல்லது வீடியோ பதிவு செய்யப்படாது. நீங்கள் எந்த நேரத்திலும் ஆலோசகரை மாற்றலாம் அல்லது ஒப்புதலைத் திரும்பப் பெறலாம்.'
    ),
    (
        'emergency_notice', 1, 'ta',
        'அவசர மற்றும் நெருக்கடி உதவி அறிவிப்பு (v1)',
        'MindWell ஒரு அவசர சேவை அல்ல. நீங்கள் உடனடி ஆபத்தில் இருந்தால் 1333 (CCCline), 1926 (தேசிய மனநல உதவி எண்), 011 269 2909 (சுமித்ரயோ), 1990 (சுவ செரிய), அல்லது 119 ஐ அழைக்கவும்.'
    )
ON CONFLICT (kind, version, locale) DO NOTHING;

-- +goose Down
-- Seeded consent_documents are protected by trg_consent_documents_immutable and are not deleted on rollback.
SELECT 1;
