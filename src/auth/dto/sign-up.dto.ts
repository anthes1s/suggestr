import {
  IsEmail,
  IsNotEmpty,
  IsString,
  IsStrongPassword,
} from 'class-validator';
import {
  DEFAULT_PASSWORD_MIN_LENGTH,
  DEFAULT_PASSWORD_MIN_LOWERCASE,
  DEFAULT_PASSWORD_MIN_NUMBERS,
  DEFAULT_PASSWORD_MIN_SYMBOLS,
  DEFAULT_PASSWORD_MIN_UPPERCASE,
} from '../constants/strong-password.const';

export class SignUpDTO {
  @IsNotEmpty()
  @IsString()
  name: string;

  @IsNotEmpty()
  @IsEmail()
  email: string;

  @IsNotEmpty()
  @IsStrongPassword({
    minLength: DEFAULT_PASSWORD_MIN_LENGTH,
    minLowercase: DEFAULT_PASSWORD_MIN_LOWERCASE,
    minUppercase: DEFAULT_PASSWORD_MIN_UPPERCASE,
    minNumbers: DEFAULT_PASSWORD_MIN_NUMBERS,
    minSymbols: DEFAULT_PASSWORD_MIN_SYMBOLS,
  })
  password: string;
}
