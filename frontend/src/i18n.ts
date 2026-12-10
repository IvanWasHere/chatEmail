// i18next is wired for future translations (PRD §11). Components call t(key, englishDefault),
// so English works without a lookup; locales/en.json is the catalogue translators start from.
import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import en from './locales/en.json'

void i18n.use(initReactI18next).init({
  resources: { en: { translation: en } },
  lng: 'en',
  fallbackLng: 'en',
  interpolation: { escapeValue: false },
  returnEmptyString: false,
})

export default i18n
