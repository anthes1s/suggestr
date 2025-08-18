import {
  IsEmail,
  IsNotEmpty,
  IsString,
  IsStrongPassword,
} from 'class-validator';
import { DEFAULT_PASSWORD_MIN_LENGTH } from '../constants/strong-password.const';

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
  })
  password: string;
}
