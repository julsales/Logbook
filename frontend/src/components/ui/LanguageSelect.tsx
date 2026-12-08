import {LANGUAGE_CHOICES, useT} from '../../i18n';
import type {LanguagePreference} from '../../i18n';

type LanguageSelectProps = {
  value: LanguagePreference;
  onChange: (code: LanguagePreference) => void;
  className?: string;
};

/** The interface language: Auto (the system language) or one of the languages the app is translated into. */
export function LanguageSelect({value, onChange, className = 'lb-in'}: LanguageSelectProps) {
  const t = useT();
  return (
    <select
      className={className}
      value={value}
      onChange={(event) => onChange(event.target.value as LanguagePreference)}
    >
      {LANGUAGE_CHOICES.map((option) => (
        <option key={option.code} value={option.code} lang={option.code === 'auto' ? undefined : option.code}>
          {option.code === 'auto' ? t('settings.languageAuto') : option.name}
        </option>
      ))}
    </select>
  );
}
